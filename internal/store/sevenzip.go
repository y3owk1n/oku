package store

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"

	"github.com/ulikunitz/xz/lzma"
)

const (
	// max7zEntries is how many files or streams a 7z archive may list. The 7z
	// library allocates memory for as many as the header claims.
	max7zEntries = 1 << 20
	// max7zHeader is how many bytes the header may have once it is unpacked.
	max7zHeader = 64 << 20
	// max7zDictionary is how much memory one decompressor may ask for. 7-Zip uses
	// up to 256 MiB at its highest level.
	max7zDictionary = 512 << 20
)

// The property ids and compression methods of a 7z header.
const (
	id7zEnd = iota
	id7zHeader
	_
	_
	id7zMainStreams
	id7zFiles
	id7zPack
	id7zUnpack
	id7zSubStreams
	id7zSize
	id7zCRC
	id7zFolder
	id7zUnpackSize
	id7zNumStreams

	id7zEncodedHeader = 0x17

	method7zLZMA  = "\x03\x01\x01"
	method7zLZMA2 = "\x21"
	method7zPPMd  = "\x03\x04\x01"
)

var errDamaged7z = errors.New("the 7z archive is damaged")

// check7z reads the header of the 7z archive in r up to its count of files. It
// fails when the header claims more entries or memory than oku allows. It parses
// the header as the 7z library does, so both read the same counts.
func check7z(r io.ReaderAt, size int64) error {
	var start [32]byte
	if _, err := r.ReadAt(start[:], 0); err != nil {
		return errDamaged7z
	}

	at, length := binary.LittleEndian.Uint64(start[12:]), binary.LittleEndian.Uint64(start[20:])
	if at > uint64(size) || length > uint64(size) || 32+at+length > uint64(size) {
		return errDamaged7z
	}

	if length > max7zHeader {
		return errors.New("the header of the 7z archive is too large")
	}

	data := make([]byte, length)
	if _, err := r.ReadAt(data, 32+int64(at)); err != nil {
		return errDamaged7z
	}

	h := &header7z{Reader: bytes.NewReader(data)}

	id := h.id()
	if id == id7zEncodedHeader {
		h.streams()

		if h.err != nil {
			return h.err
		}

		data, err := h.unpack(r, size)
		if err != nil {
			return err
		}

		h = &header7z{Reader: bytes.NewReader(data)}
		id = h.id()
	}

	if id != id7zHeader {
		return errDamaged7z
	}

	id = h.id()
	if id == id7zMainStreams {
		h.streams()
		id = h.id()
	}

	if id == id7zFiles {
		h.count()
	}

	return h.err
}

// header7z reads a 7z header. After the first error it reads zeros.
type header7z struct {
	*bytes.Reader
	err error

	// These describe the first folder, which holds the header when it is packed.
	packAt, packSize, unpackSize uint64
	method, properties           string
	folders                      uint64
}

func (h *header7z) fail(err error) {
	if h.err == nil {
		h.err = err
	}

	h.Reset(nil)
}

func (h *header7z) id() byte {
	b, err := h.ReadByte()
	if err != nil {
		h.fail(errDamaged7z)
	}

	return b
}

func (h *header7z) expect(id byte) {
	if h.id() != id {
		h.fail(errDamaged7z)
	}
}

// number reads an integer whose first byte says, by its leading ones, how many
// bytes follow.
func (h *header7z) number() uint64 {
	first := h.id()

	var value uint64

	for i, mask := 0, byte(0x80); i < 8; i, mask = i+1, mask>>1 {
		if first&mask == 0 {
			return value | uint64(first&(mask-1))<<(8*i)
		}

		value |= uint64(h.id()) << (8 * i)
	}

	return value
}

// count reads how many entries follow. Each takes at least a byte of the header.
func (h *header7z) count() uint64 {
	n := h.number()
	if n > max7zEntries || n > uint64(h.Len()) {
		h.fail(fmt.Errorf("the 7z archive claims %d entries, more than it can hold", n))

		return 0
	}

	return n
}

func (h *header7z) bytes(n uint64) string {
	if n > uint64(h.Len()) {
		h.fail(errDamaged7z)

		return ""
	}

	data := make([]byte, n)
	if _, err := io.ReadFull(h, data); err != nil {
		h.fail(errDamaged7z)
	}

	return string(data)
}

// checksums skips the checksums of n entries. A bit per entry says which have
// one, unless the first byte says that all do.
func (h *header7z) checksums(n uint64) {
	defined := n

	if h.id() == 0 {
		defined = 0

		for i, b := range []byte(h.bytes((n + 7) / 8)) {
			for bit := range uint64(8) {
				if uint64(i)*8+bit < n && b&(0x80>>bit) != 0 {
					defined++
				}
			}
		}
	}

	h.bytes(4 * defined)
}

// streams reads the description of the packed streams, the folders that unpack
// them, and the files in each folder.
func (h *header7z) streams() {
	id := h.id()

	if id == id7zPack {
		h.packAt = h.number()
		packed := h.count()

		id = h.id()
		if id == id7zSize {
			for i := range packed {
				if size := h.number(); i == 0 {
					h.packSize = size
				}
			}

			id = h.id()
		}

		if id == id7zCRC {
			h.checksums(packed)
			id = h.id()
		}

		if id != id7zEnd {
			h.fail(errDamaged7z)
		}

		id = h.id()
	}

	if id == id7zUnpack {
		h.expect(id7zFolder)
		h.folders = h.count()
		h.expect(0)

		var outputs uint64
		for range h.folders {
			outputs += h.folder()
		}

		h.expect(id7zUnpackSize)

		for i := range outputs {
			if size := h.number(); i == 0 {
				h.unpackSize = size
			}
		}

		id = h.id()
		if id == id7zCRC {
			h.checksums(h.folders)
			id = h.id()
		}

		if id != id7zEnd {
			h.fail(errDamaged7z)
		}

		id = h.id()
	}

	if id == id7zSubStreams {
		h.subStreams()
		id = h.id()
	}

	if id != id7zEnd {
		h.fail(errDamaged7z)
	}
}

// folder reads one chain of decompressors and returns how many outputs it has.
func (h *header7z) folder() uint64 {
	var inputs, outputs uint64

	for range h.count() {
		flags := h.id()
		method := h.bytes(uint64(flags & 0xf))
		in, out := uint64(1), uint64(1)

		if flags&0x10 != 0 {
			in, out = h.count(), h.count()
		}

		properties := ""
		if flags&0x20 != 0 {
			properties = h.bytes(h.count())
		}

		if memory := memory7z(method, properties); memory > max7zDictionary {
			h.fail(fmt.Errorf("the 7z archive needs %d MiB of memory to unpack, more than the %d MiB that oku allows",
				memory>>20, max7zDictionary>>20))
		}

		if h.method == "" {
			h.method, h.properties = method, properties
		}

		inputs, outputs = inputs+in, outputs+out
	}

	if outputs == 0 || inputs < outputs-1 {
		h.fail(errDamaged7z)

		return 0
	}

	// Each pair links an output to an input. The inputs left over are packed
	// streams, and a single one needs no index.
	for range 2 * (outputs - 1) {
		h.number()
	}

	if packed := inputs - (outputs - 1); packed > 1 {
		for range packed {
			h.number()
		}
	}

	return outputs
}

// memory7z returns the memory that a decompressor allocates before it reads any
// data, which its properties set.
func memory7z(method, properties string) uint64 {
	switch {
	case (method == method7zLZMA || method == method7zPPMd) && len(properties) >= 5:
		return uint64(binary.LittleEndian.Uint32([]byte(properties[1:])))
	case method == method7zLZMA2 && len(properties) >= 1:
		bits := properties[0] & 0x3f

		return uint64(2|bits&1) << (bits/2 + 11)
	}

	return 0
}

func (h *header7z) subStreams() {
	files := h.folders
	perFolder := make([]uint64, h.folders)

	for i := range perFolder {
		perFolder[i] = 1
	}

	id := h.id()
	if id == id7zNumStreams {
		files = 0

		for i := range perFolder {
			perFolder[i] = h.count()
			files += perFolder[i]
		}

		if files > max7zEntries {
			h.fail(fmt.Errorf("the 7z archive claims %d entries, more than it can hold", files))

			return
		}

		id = h.id()
	}

	if id == id7zSize {
		for _, n := range perFolder {
			// The size of the last file is what remains of the folder.
			for i := uint64(1); i < n; i++ {
				h.number()
			}
		}

		id = h.id()
	}

	if id == id7zCRC {
		h.checksums(files)
		id = h.id()
	}

	if id != id7zEnd {
		h.fail(errDamaged7z)
	}
}

// unpack returns the header that h describes. 7-Zip packs it with LZMA.
func (h *header7z) unpack(r io.ReaderAt, size int64) ([]byte, error) {
	if h.unpackSize > max7zHeader {
		return nil, errors.New("the header of the 7z archive is too large")
	}

	if h.packAt > uint64(size) || h.packSize > uint64(size) {
		return nil, errDamaged7z
	}

	if h.folders != 1 || h.method != method7zLZMA || len(h.properties) != 5 {
		return nil, errors.New("oku reads a 7z header that is plain or packed with LZMA, and this one is neither")
	}

	start := binary.LittleEndian.AppendUint64([]byte(h.properties), h.unpackSize)
	packed := io.NewSectionReader(r, 32+int64(h.packAt), int64(h.packSize))

	reader, err := lzma.NewReader(io.MultiReader(bytes.NewReader(start), packed))
	if err != nil {
		return nil, fmt.Errorf("read the header of the 7z archive: %w", err)
	}

	data := make([]byte, h.unpackSize)
	if _, err := io.ReadFull(reader, data); err != nil {
		return nil, fmt.Errorf("read the header of the 7z archive: %w", err)
	}

	return data, nil
}

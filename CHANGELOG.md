# Changelog

## [0.20.0](https://github.com/y3owk1n/oku/compare/v0.19.0...v0.20.0) (2026-12-29)


### Features

* **files:** set single keys of a JSON file with merge ([#573](https://github.com/y3owk1n/oku/issues/573)) ([56117c3](https://github.com/y3owk1n/oku/commit/56117c314d5b745dd3ec43ea0f2c8250f6e7d17d))
* **sandbox:** keep processes and memory for the user during a build ([#564](https://github.com/y3owk1n/oku/issues/564)) ([00a257e](https://github.com/y3owk1n/oku/commit/00a257e5dcc34929bf913f4a923dd2e921ea1be2))
* **sandbox:** unpack a .pkg in the macOS sandbox ([#563](https://github.com/y3owk1n/oku/issues/563)) ([d3e985f](https://github.com/y3owk1n/oku/commit/d3e985f3ed0f0aaef8e33cbf6bbbe47b7d08ea0f))
* **setup:** let oku sandbox builds on Ubuntu with one command ([#561](https://github.com/y3owk1n/oku/issues/561)) ([ac7c7b8](https://github.com/y3owk1n/oku/commit/ac7c7b8acea666d9bf9e2644928058f93a6b8060))
* **store:** continue a download that broke off ([#560](https://github.com/y3owk1n/oku/issues/560)) ([1cc52f8](https://github.com/y3owk1n/oku/commit/1cc52f8265346b018c7be2c6e7405edce73527e7))


### Bug Fixes

* **build:** fail on a named pipe that a build command left ([#558](https://github.com/y3owk1n/oku/issues/558)) ([cd3cf4a](https://github.com/y3owk1n/oku/commit/cd3cf4ad705ad7cae522d9850a527c96c11db3e3))
* **build:** give a cargo build the rustc on PATH ([#565](https://github.com/y3owk1n/oku/issues/565)) ([6d1f997](https://github.com/y3owk1n/oku/commit/6d1f9975e535419bd5369ff126381e0723aa3a43))
* **build:** stop a build command from sending oku outside the build ([#553](https://github.com/y3owk1n/oku/issues/553)) ([9c29d34](https://github.com/y3owk1n/oku/commit/9c29d34433843e8783d2c3a6fa8d7974a99475bd))
* **files:** stop when a file replaced the link that oku made ([#576](https://github.com/y3owk1n/oku/issues/576)) ([2b8a5e3](https://github.com/y3owk1n/oku/commit/2b8a5e395274784979f4de67b3739eb412b17f07))
* **sandbox:** give a Linux build its own keys, shared memory and devices ([#556](https://github.com/y3owk1n/oku/issues/556)) ([e218069](https://github.com/y3owk1n/oku/commit/e21806972c62310fda22d0623101a23d68a8a717))
* **sandbox:** keep a macOS build away from other programs and services ([#555](https://github.com/y3owk1n/oku/issues/555)) ([039f7e0](https://github.com/y3owk1n/oku/commit/039f7e0f4c4a90b246159995be4d9f0ea6bab4d4))
* **sandbox:** let a Linux build open only network and Unix sockets ([#559](https://github.com/y3owk1n/oku/issues/559)) ([c600ddc](https://github.com/y3owk1n/oku/commit/c600ddc795b7db09692b48508c2392a01351688a))
* **sandbox:** stop every process a build leaves on macOS ([#569](https://github.com/y3owk1n/oku/issues/569)) ([bf6669d](https://github.com/y3owk1n/oku/commit/bf6669d232f87f5461b041bfe9e26a55922d1a70))
* **settings:** write a changed setting once ([#572](https://github.com/y3owk1n/oku/issues/572)) ([16f55d7](https://github.com/y3owk1n/oku/commit/16f55d750d8f9ba6c6287128e8d4cbc7e0e359dc))
* **settings:** write a setting again that changed outside oku ([#571](https://github.com/y3owk1n/oku/issues/571)) ([029d275](https://github.com/y3owk1n/oku/commit/029d275d3ae18d6dcc9dda7ff5c06c62b4c1a1b7))
* **store:** install a .pkg that has absolute links to its own files ([#566](https://github.com/y3owk1n/oku/issues/566)) ([f3b9869](https://github.com/y3owk1n/oku/commit/f3b9869d407424905cbd4e840d767dc869b02128))
* **store:** refuse a 7z archive that claims too many files ([#567](https://github.com/y3owk1n/oku/issues/567)) ([57c86af](https://github.com/y3owk1n/oku/commit/57c86af19700312061648790e43c7f9b6b05c5a5))
* **store:** report a damaged 7z archive instead of crashing ([#562](https://github.com/y3owk1n/oku/issues/562)) ([c05ad34](https://github.com/y3owk1n/oku/commit/c05ad345d73b443d38978178088790bcd50e1734))


### Documentation

* add a logo ([#568](https://github.com/y3owk1n/oku/issues/568)) ([751c9ae](https://github.com/y3owk1n/oku/commit/751c9aec0e416fdc3bf08bed6fb805605fe9d617))
* add skills for coding agents ([#575](https://github.com/y3owk1n/oku/issues/575)) ([c30f6da](https://github.com/y3owk1n/oku/commit/c30f6da04e7e921abf90dc9a504862d278735d13))
* move inference to its own page and shorten long sentences ([#577](https://github.com/y3owk1n/oku/issues/577)) ([ed6f671](https://github.com/y3owk1n/oku/commit/ed6f671fb99e96c95d443aaa7b3f05a751dc1517))

## [0.19.0](https://github.com/y3owk1n/oku/compare/v0.18.5...v0.19.0) (2026-12-24)


### Features

* **doctor:** check that the store shares files, and count old paths ([#528](https://github.com/y3owk1n/oku/issues/528)) ([1ef426f](https://github.com/y3owk1n/oku/commit/1ef426f8bf8ef02df336e3e31c954ef759b042bd))
* **gc:** delete old generations by a rule in config.toml ([#526](https://github.com/y3owk1n/oku/issues/526)) ([12cd790](https://github.com/y3owk1n/oku/commit/12cd790a2cbd2db09c91339bbb234ae7327fa828))
* **hook:** run a package's completions on the first Tab ([#547](https://github.com/y3owk1n/oku/issues/547)) ([bd94590](https://github.com/y3owk1n/oku/commit/bd945900378b221fe329da60979660452e74b234))
* **resolve:** take a version that starts with the v of its tag ([#534](https://github.com/y3owk1n/oku/issues/534)) ([b605724](https://github.com/y3owk1n/oku/commit/b605724e0c0c74a755ce54234946c1fc66111126))
* **schema:** release a JSON Schema for oku.toml and manifests ([#551](https://github.com/y3owk1n/oku/issues/551)) ([5dc5218](https://github.com/y3owk1n/oku/commit/5dc52187f57ec9473da06c723eb95c62ea03de1d))
* **sync:** name the changes of oku.lock in a dry run and a diff ([#527](https://github.com/y3owk1n/oku/issues/527)) ([17a062a](https://github.com/y3owk1n/oku/commit/17a062a9d8a9ab46e99ac1431fe9bc68617a4a3d))


### Bug Fixes

* **build:** ask about each part of a manifest that needs approval ([#540](https://github.com/y3owk1n/oku/issues/540)) ([5702e88](https://github.com/y3owk1n/oku/commit/5702e8894f931f98c1630d66f4cffbe36fb51a4e))
* **cli:** print control characters in lists and locks as text ([#541](https://github.com/y3owk1n/oku/issues/541)) ([2d6cb8f](https://github.com/y3owk1n/oku/commit/2d6cb8fcb8831cf14017645ad2c776ba61bb1c9c))
* **forge:** count a release's age from its newest file ([#545](https://github.com/y3owk1n/oku/issues/545)) ([83cf3c6](https://github.com/y3owk1n/oku/commit/83cf3c6bddc242ad0b3824fd25efb396d4d301e6))
* **host:** accept only package names in [host] ([#535](https://github.com/y3owk1n/oku/issues/535)) ([d1d0334](https://github.com/y3owk1n/oku/commit/d1d0334b579541f954460061e39fb12b9cc54c09))
* **install:** check the age of a release named like a prefix pin ([#544](https://github.com/y3owk1n/oku/issues/544)) ([b363ab5](https://github.com/y3owk1n/oku/commit/b363ab5c6493fb5d1ba434acb09869a13a5770a4))
* **manifest:** give the same error on every run ([#532](https://github.com/y3owk1n/oku/issues/532)) ([0d38f94](https://github.com/y3owk1n/oku/commit/0d38f94e7813387f8d876a8777d74d1ff17a9c1c))
* **manifest:** refuse a dep version or bin args of the wrong type ([#550](https://github.com/y3owk1n/oku/issues/550)) ([cc3b8db](https://github.com/y3owk1n/oku/commit/cc3b8db886decb7f4f9576b193ecd41993ece23b))
* **network:** check every host that git and git-lfs connect to ([#543](https://github.com/y3owk1n/oku/issues/543)) ([3bd39ad](https://github.com/y3owk1n/oku/commit/3bd39adb4c43ec9204bbcaad3372180622856020))
* **project:** ask about the sources in a project's own manifests ([#539](https://github.com/y3owk1n/oku/issues/539)) ([1bda792](https://github.com/y3owk1n/oku/commit/1bda79292e1ec5d3aebeea0d021494605dc33136))
* **project:** check the manifests that a project's oku.lock holds ([#537](https://github.com/y3owk1n/oku/issues/537)) ([c0ead3f](https://github.com/y3owk1n/oku/commit/c0ead3fe9212363b4f1dd72fa53face2e7e8eebe))
* **project:** refuse a pinned commit that is not on the default branch ([#538](https://github.com/y3owk1n/oku/issues/538)) ([2946b2e](https://github.com/y3owk1n/oku/commit/2946b2e16d0ff293838eb539e4f49bc4cc708903))
* **project:** stop a cloned project from choosing what git runs ([#536](https://github.com/y3owk1n/oku/issues/536)) ([114e35a](https://github.com/y3owk1n/oku/commit/114e35a2486dd3c3628bf1a194c15f9b7d2684f6))
* **shell:** run wrapped programs in oku shell and oku run on Windows ([#549](https://github.com/y3owk1n/oku/issues/549)) ([771a6a5](https://github.com/y3owk1n/oku/commit/771a6a559fdc52a1eb2a4da5ffc6f7a2dff4812d))
* **store:** share identical files on macOS again ([#522](https://github.com/y3owk1n/oku/issues/522)) ([3af65c8](https://github.com/y3owk1n/oku/commit/3af65c8bc139f184e4e6d8c4524a1c80c0a8b729))
* **trust:** ask before oku opens a path on another machine ([#546](https://github.com/y3owk1n/oku/issues/546)) ([110cd7d](https://github.com/y3owk1n/oku/commit/110cd7d4a179350d38d06fe8207b22c78d03e40d))
* **update:** show the changed files of an included list and ask ([#542](https://github.com/y3owk1n/oku/issues/542)) ([eee9486](https://github.com/y3owk1n/oku/commit/eee9486d838c88c09cfa0f1785c2aa491098446b))
* **update:** warn when upstream replaced a file at the same version ([#524](https://github.com/y3owk1n/oku/issues/524)) ([d982649](https://github.com/y3owk1n/oku/commit/d982649c897d1df5787a367c65fa93e2d24a1134))
* **windows:** complete programs from their packages' completion files ([#548](https://github.com/y3owk1n/oku/issues/548)) ([b2a1f81](https://github.com/y3owk1n/oku/commit/b2a1f814d25f4c7c6241747588c4ff6089b623b8))


### Performance Improvements

* **du:** scan four store paths at once ([#533](https://github.com/y3owk1n/oku/issues/533)) ([5341ddd](https://github.com/y3owk1n/oku/commit/5341ddd4eebd935b3d8ccc104a7a2020d337b411))
* **outdated:** run git once for each git source ([#525](https://github.com/y3owk1n/oku/issues/525)) ([845a1c9](https://github.com/y3owk1n/oku/commit/845a1c99a307bd3ae2ffbc4f10c24980a9c4f416))

## [0.18.5](https://github.com/y3owk1n/oku/compare/v0.18.4...v0.18.5) (2026-11-11)


### Bug Fixes

* **install:** set oku up through the user PATH when Group Policy blocks PowerShell profiles ([#514](https://github.com/y3owk1n/oku/issues/514)) ([c3880b3](https://github.com/y3owk1n/oku/commit/c3880b3203e7d34ff42c3d0dedf668f92d6c05ee))

## [0.18.4](https://github.com/y3owk1n/oku/compare/v0.18.3...v0.18.4) (2026-10-29)


### Bug Fixes

* **ref:** fetch a git+ clone again when a killed git left a lock in it ([#510](https://github.com/y3owk1n/oku/issues/510)) ([ba5dc87](https://github.com/y3owk1n/oku/commit/ba5dc87214f40006c32302c0899ef34e6a5060f1))

## [0.18.3](https://github.com/y3owk1n/oku/compare/v0.18.2...v0.18.3) (2026-10-19)


### Bug Fixes

* **store:** run a build dep's program from its real file on Windows ([#507](https://github.com/y3owk1n/oku/issues/507)) ([de74842](https://github.com/y3owk1n/oku/commit/de74842d3a2ed753cd6be468228ebca5bcad9a91))
* **store:** run go, npm and pip vendor steps through PowerShell on Windows ([#504](https://github.com/y3owk1n/oku/issues/504)) ([ef3f3a0](https://github.com/y3owk1n/oku/commit/ef3f3a044afc569c4b0d9473449d290da83cb61c))

## [0.18.2](https://github.com/y3owk1n/oku/compare/v0.18.1...v0.18.2) (2026-10-19)


### Bug Fixes

* **store:** share one download between packages that need the same file ([#501](https://github.com/y3owk1n/oku/issues/501)) ([9a52ba0](https://github.com/y3owk1n/oku/commit/9a52ba0cbd72d367dc83979cd016e2e261cadddd))

## [0.18.1](https://github.com/y3owk1n/oku/compare/v0.18.0...v0.18.1) (2026-10-15)


### Bug Fixes

* **hook:** say a project that was never synced has its packages not installed yet ([#497](https://github.com/y3owk1n/oku/issues/497)) ([9f60b60](https://github.com/y3owk1n/oku/commit/9f60b60f5ef643e99b5fab7973ec3c2c182dc522))
* **ui:** print home paths from ~ in sync notices and through a linked home ([#495](https://github.com/y3owk1n/oku/issues/495)) ([4ad0ad2](https://github.com/y3owk1n/oku/commit/4ad0ad20a49bbf67b593511009398385717b54f3))


### Documentation

* add demo clips for every guide ([#498](https://github.com/y3owk1n/oku/issues/498)) ([7224854](https://github.com/y3owk1n/oku/commit/72248541f37c7d82f0a53ac4f8407a08a2f83fb0))

## [0.18.0](https://github.com/y3owk1n/oku/compare/v0.17.1...v0.18.0) (2026-10-14)


### Features

* **service:** start an interactive Linux service with the graphical session ([#490](https://github.com/y3owk1n/oku/issues/490)) ([a9871e8](https://github.com/y3owk1n/oku/commit/a9871e81778f4d5ba40c4eb98ca879fab5c4ce69))


### Bug Fixes

* **lock:** label the check of every lock platform on update ([#494](https://github.com/y3owk1n/oku/issues/494)) ([7cd0791](https://github.com/y3owk1n/oku/commit/7cd079143c6cd9d467b8b1b41824aa21655e6415))
* **lock:** pin build deps for the platforms that build, from any host ([#488](https://github.com/y3owk1n/oku/issues/488)) ([7077652](https://github.com/y3owk1n/oku/commit/70776522ad1c81c6aac1fdf403068f921b86e1e0))

## [0.17.1](https://github.com/y3owk1n/oku/compare/v0.17.0...v0.17.1) (2026-10-12)


### Bug Fixes

* **lock:** record a published source digest as published on every platform ([#485](https://github.com/y3owk1n/oku/issues/485)) ([40db18d](https://github.com/y3owk1n/oku/commit/40db18dbb5af1699f7beafb2c0d5ecbb9d134bc9))
* **sandbox:** let a build move files between directories on Linux 7.1+ ([#483](https://github.com/y3owk1n/oku/issues/483)) ([f1038fe](https://github.com/y3owk1n/oku/commit/f1038fe40e643d0065f7acc6652ca3f62114e4f1))

## [0.17.0](https://github.com/y3owk1n/oku/compare/v0.16.0...v0.17.0) (2026-10-11)


### Features

* **files:** one [files] entry may place the same file at several targets ([#478](https://github.com/y3owk1n/oku/issues/478)) ([55ecad3](https://github.com/y3owk1n/oku/commit/55ecad3748b7a9760a083ce700149ebab50be25f))
* **ref:** read a pasted repo URL as its github:, gitlab: or codeberg: ref ([#476](https://github.com/y3owk1n/oku/issues/476)) ([d8dc4ce](https://github.com/y3owk1n/oku/commit/d8dc4cedfed801a943941218929cfae58f71e29b))
* **self:** add `man` pages ([#477](https://github.com/y3owk1n/oku/issues/477)) ([898e989](https://github.com/y3owk1n/oku/commit/898e989e24d24893fda728c1b5902205e7234683))
* **service:** interactive services get the scheduling of an app ([#472](https://github.com/y3owk1n/oku/issues/472)) ([f2fc657](https://github.com/y3owk1n/oku/commit/f2fc657dc2f4aac87c4e746c609439df69c7d451))
* **settings:** fill {{home}} and [vars] into settings strings ([#479](https://github.com/y3owk1n/oku/issues/479)) ([2d6e0f8](https://github.com/y3owk1n/oku/commit/2d6e0f811e4fd1fc65e00ca1482305492b79ec18))

## [0.16.0](https://github.com/y3owk1n/oku/compare/v0.15.0...v0.16.0) (2026-10-10)


### Features

* **add:** make --dry-run the only preview flag and drop --plan ([#461](https://github.com/y3owk1n/oku/issues/461)) ([0969311](https://github.com/y3owk1n/oku/commit/0969311bb27cbea28503faac1742edddb372d8c2))
* **cli:** add --exit-code so a check exits with 2 when there is work ([#447](https://github.com/y3owk1n/oku/issues/447)) ([f2adc2a](https://github.com/y3owk1n/oku/commit/f2adc2a3015c8b5be304007a4ac609d6b0c7de29))
* **cli:** complete package names, generations and more from local files ([#448](https://github.com/y3owk1n/oku/issues/448)) ([708f3db](https://github.com/y3owk1n/oku/commit/708f3dba62b67f46d7964fa4ab52b29ff0e696ff))
* **cli:** give remove and rollback --dry-run and --system ([#452](https://github.com/y3owk1n/oku/issues/452)) ([1890003](https://github.com/y3owk1n/oku/commit/1890003f0f4767a2eacde79b28c4f61f66060fce))
* **cli:** print the changes of a dry run and the release check as JSON ([#453](https://github.com/y3owk1n/oku/issues/453)) ([9e3b817](https://github.com/y3owk1n/oku/commit/9e3b817a3122c87ed0ab916309e09f4af4dbdfca))
* **completions:** let packages ship PowerShell completions that the hook loads ([#465](https://github.com/y3owk1n/oku/issues/465)) ([516e025](https://github.com/y3owk1n/oku/commit/516e0256cf789b6d1fd067f31d44ad7c13dba163))
* **diff:** show what changed between two generations or two locks ([#462](https://github.com/y3owk1n/oku/issues/462)) ([ff52d21](https://github.com/y3owk1n/oku/commit/ff52d21c036b2560783c8a4fa7ccf34185a2b306))
* **gc:** print what a dry run would remove as JSON ([#454](https://github.com/y3owk1n/oku/issues/454)) ([5e67944](https://github.com/y3owk1n/oku/commit/5e679443d8e8adc9adf05fd3b2371f0a98a1e7ec))
* **list:** let an include take a when, so a whole list can differ by machine ([#460](https://github.com/y3owk1n/oku/issues/460)) ([5d2febb](https://github.com/y3owk1n/oku/commit/5d2febb45bd7545691fe08f78250958f8526e13a))
* **list:** let when name a host, so a list can differ by machine ([#459](https://github.com/y3owk1n/oku/issues/459)) ([b8049fd](https://github.com/y3owk1n/oku/commit/b8049fd5293360aabf6446d697b95ac61429278a))
* **service:** run a service as a job on a schedule ([#466](https://github.com/y3owk1n/oku/issues/466)) ([c9a5383](https://github.com/y3owk1n/oku/commit/c9a5383f08a3d8ffe14d38105a6742f81fffb395))
* **status:** trace each request and wait to the file OKU_TRACE names ([#444](https://github.com/y3owk1n/oku/issues/444)) ([faf0269](https://github.com/y3owk1n/oku/commit/faf026908e976df5afcaccd45df48434f3325804))
* **sync:** merge an oku.lock that git left with conflicts ([#464](https://github.com/y3owk1n/oku/issues/464)) ([5846678](https://github.com/y3owk1n/oku/commit/584667840b524f7f3a4b2f759debc42364038ab6))
* **sync:** show how each file would change with --dry-run --diff ([#463](https://github.com/y3owk1n/oku/issues/463)) ([4ed22ed](https://github.com/y3owk1n/oku/commit/4ed22ede31d0d62be7c80f44e26cbb3d8e454500))


### Bug Fixes

* **cli:** name the github: ref of an argument that reads as a repo ([#446](https://github.com/y3owk1n/oku/issues/446)) ([5ebb85d](https://github.com/y3owk1n/oku/commit/5ebb85dd8d75d020546eee2f5c5dc6ade9c1fd7b))
* **cli:** read -v before a command as that command's --verbose ([#449](https://github.com/y3owk1n/oku/issues/449)) ([83a8cc2](https://github.com/y3owk1n/oku/commit/83a8cc23b2ec89cc90421352ff54dbe422229b43))
* **cli:** take pwsh and powershell for PowerShell everywhere ([#455](https://github.com/y3owk1n/oku/issues/455)) ([00b1b98](https://github.com/y3owk1n/oku/commit/00b1b982eb1c9275fbd459f5534c67b14f07f61f))
* correct the docs and the bugs the docs audit found ([#470](https://github.com/y3owk1n/oku/issues/470)) ([21d5e15](https://github.com/y3owk1n/oku/commit/21d5e15fb225502d0abc3de09726e5f95200fafe))
* **forge:** read a GitLab project's HEAD from its commit at HEAD ([#451](https://github.com/y3owk1n/oku/issues/451)) ([727a7e2](https://github.com/y3owk1n/oku/commit/727a7e2f0b81156b74f78df1ab6b8cf0b3c4c73c))
* **list:** refuse an age too long to count ([#432](https://github.com/y3owk1n/oku/issues/432)) ([a298cef](https://github.com/y3owk1n/oku/commit/a298cef5c3ad8791afdf68fd32bb6c7986c129fc))
* **network:** reach a host over IPv4 when IPv6 drops and name slow hosts ([#428](https://github.com/y3owk1n/oku/issues/428)) ([f55a401](https://github.com/y3owk1n/oku/commit/f55a401104e0cff5bb2bfddf1ab3843baee3f148))
* **outdated:** say oku update takes a version only when it would ([#456](https://github.com/y3owk1n/oku/issues/456)) ([5bef044](https://github.com/y3owk1n/oku/commit/5bef044a2060f72198ed32e605234090bc5be11f))
* **ref:** remember which path held a #name manifest at a commit ([#427](https://github.com/y3owk1n/oku/issues/427)) ([60b6eeb](https://github.com/y3owk1n/oku/commit/60b6eebf22c4cb0d33aafd9ba6e88c9f240efad2))
* refuse an answer over its size limit instead of reading part of it ([#433](https://github.com/y3owk1n/oku/issues/433)) ([ba86513](https://github.com/y3owk1n/oku/commit/ba86513bbeec53b1c10b6c5fe58a965ead5e0951))
* **resolve:** check the age of a Go version that fits a prefix or range ([#431](https://github.com/y3owk1n/oku/issues/431)) ([4ededaa](https://github.com/y3owk1n/oku/commit/4ededaa20d1a90ba148418d5caa15475928be5fe))
* **rollback:** say when the list's version will move a package again ([#450](https://github.com/y3owk1n/oku/issues/450)) ([49b8945](https://github.com/y3owk1n/oku/commit/49b8945e8d43032d2cd02637d3f9b07d0c03bc30))
* **rollback:** undo the change that made the active generation ([#430](https://github.com/y3owk1n/oku/issues/430)) ([fe76926](https://github.com/y3owk1n/oku/commit/fe769263319cad192cae6eeee519740d147479e5))
* **store:** read each checksum file once per command ([#426](https://github.com/y3owk1n/oku/issues/426)) ([01f3643](https://github.com/y3owk1n/oku/commit/01f36432a90de6143c8e915a555027a48d3b96d6))
* **sync:** keep an adopted list once the change committed ([#429](https://github.com/y3owk1n/oku/issues/429)) ([bc33484](https://github.com/y3owk1n/oku/commit/bc3348458357d6371bcef8b29f943c987e59d135))
* **sync:** read locked manifests without asking the host and hide short waits ([#424](https://github.com/y3owk1n/oku/issues/424)) ([e3c4fa3](https://github.com/y3owk1n/oku/commit/e3c4fa3800e0362461361af4c504ed3dd7d1b40c))


### Performance Improvements

* **cli:** ask for an inferred package's releases while its manifest is read ([#445](https://github.com/y3owk1n/oku/issues/445)) ([83bdb99](https://github.com/y3owk1n/oku/commit/83bdb99f623727181375e33c5dfc5798974ff863))
* **cli:** make each command's HTTP transports once ([#435](https://github.com/y3owk1n/oku/issues/435)) ([a163267](https://github.com/y3owk1n/oku/commit/a163267ac2e1700c98d93874f281b220a869807b))
* **forge:** keep the GitHub attestations found for a file ([#438](https://github.com/y3owk1n/oku/issues/438)) ([1dcae0d](https://github.com/y3owk1n/oku/commit/1dcae0d0845adefd82c0d3a7264c0c397759029a))
* **forge:** read the newest 30 GitHub releases first ([#436](https://github.com/y3owk1n/oku/issues/436)) ([b72f9d3](https://github.com/y3owk1n/oku/commit/b72f9d33082bc3d4e173871161c9098b0329f1d2))
* **infer:** infer once when the pick is the release inference read ([#434](https://github.com/y3owk1n/oku/issues/434)) ([a29574a](https://github.com/y3owk1n/oku/commit/a29574acf338c8f0eab8254ed5f6f7e98f94efea))
* **infer:** read the checksum files of a release's assets at once ([#443](https://github.com/y3owk1n/oku/issues/443)) ([afee34b](https://github.com/y3owk1n/oku/commit/afee34ba9a2bd8afcbc2846ecffe992988a03b49))
* **store:** check attestations from the answers inference read ([#437](https://github.com/y3owk1n/oku/issues/437)) ([4098899](https://github.com/y3owk1n/oku/commit/40988990c80d5ede0cb2fa23e7f4bc8935b26215))
* **store:** hash the files of a store path eight at a time ([#439](https://github.com/y3owk1n/oku/issues/439)) ([40d87ef](https://github.com/y3owk1n/oku/commit/40d87ef358424fa785d0d19f93ee1f155e35809b))
* **store:** share a new store path with the hashes its record holds ([#441](https://github.com/y3owk1n/oku/issues/441)) ([a522d3e](https://github.com/y3owk1n/oku/commit/a522d3e92f821f216f2235c32c8a403dd0d339d8))
* **store:** unzip with a faster inflater and several writers ([#440](https://github.com/y3owk1n/oku/issues/440)) ([6162b68](https://github.com/y3owk1n/oku/commit/6162b687fd77d65c8e8218c0d288e8f55c37e727))
* **xz:** copy a match in runs rather than a byte at a time ([#442](https://github.com/y3owk1n/oku/issues/442)) ([3f2abf8](https://github.com/y3owk1n/oku/commit/3f2abf8d966107828d2b00088952ef8844dadcbb))


### Documentation

* **ci:** pin the action at v0.16.0, the release with --exit-code and oku diff ([#471](https://github.com/y3owk1n/oku/issues/471)) ([e552d92](https://github.com/y3owk1n/oku/commit/e552d92367315a6b8bb96158e7526c45290992b3))
* match the help and the examples to what oku does ([#457](https://github.com/y3owk1n/oku/issues/457)) ([e330b63](https://github.com/y3owk1n/oku/commit/e330b63ff8a3107ae340f097dc89be8f96fd9189))

## [0.15.0](https://github.com/y3owk1n/oku/compare/v0.14.3...v0.15.0) (2026-10-09)


### Features

* **list:** keep building from source across updates with from_source ([#419](https://github.com/y3owk1n/oku/issues/419)) ([f4dd74a](https://github.com/y3owk1n/oku/commit/f4dd74a7f68aa5442ed00189be3a83bcaefe02e3))


### Bug Fixes

* **store:** keep a bin table's switches such as /C as written on Windows ([#423](https://github.com/y3owk1n/oku/issues/423)) ([8c181f5](https://github.com/y3owk1n/oku/commit/8c181f54f347137fc145426208edb118a7594a97))
* **store:** let completions.generate run a bin table with run on Windows ([#422](https://github.com/y3owk1n/oku/issues/422)) ([e4425ca](https://github.com/y3owk1n/oku/commit/e4425ca83fa7ee8808e6e0aeb723adba7870dfd5))
* **store:** let completions.generate run a program in an app bundle or a wrap ([#421](https://github.com/y3owk1n/oku/issues/421)) ([5c77434](https://github.com/y3owk1n/oku/commit/5c7743420557f9bf3162f8523b1af96d11917b0d))

## [0.14.3](https://github.com/y3owk1n/oku/compare/v0.14.2...v0.14.3) (2026-10-09)


### Bug Fixes

* **cli:** make manifest test apply the release age and trust checks of add ([#412](https://github.com/y3owk1n/oku/issues/412)) ([364f7d9](https://github.com/y3owk1n/oku/commit/364f7d9fe9a9e8c0d28c3b30377016889a70d1a3))
* **deps:** build with go 1.26.9 and x/net 0.60.0 ([#413](https://github.com/y3owk1n/oku/issues/413)) ([d8b850e](https://github.com/y3owk1n/oku/commit/d8b850efc476b8fb25e30a6beeb089c484aa9085))
* **manifest:** make lint refuse a shell that cannot run on the step's OS ([#415](https://github.com/y3owk1n/oku/issues/415)) ([eeb4748](https://github.com/y3owk1n/oku/commit/eeb4748c02c9c533571f87b5ee36f3de899e056e))
* **store:** take a build step's shell from the build's PATH ([#417](https://github.com/y3owk1n/oku/issues/417)) ([9750a05](https://github.com/y3owk1n/oku/commit/9750a057de23d0884cf63d79a15553a1a52985cf))


### Documentation

* **manifest:** say where a Windows shim gets its runtime dep dirs ([#416](https://github.com/y3owk1n/oku/issues/416)) ([12a25fd](https://github.com/y3owk1n/oku/commit/12a25fd59093000f489e4e1f362852a3fe5c1118))

## [0.14.2](https://github.com/y3owk1n/oku/compare/v0.14.1...v0.14.2) (2026-10-06)


### Bug Fixes

* **cli:** stop manifest test crashing on a vendor step ([#410](https://github.com/y3owk1n/oku/issues/410)) ([180d5c8](https://github.com/y3owk1n/oku/commit/180d5c8a423e5ce2f75c267c886602b641c325dc))

## [0.14.1](https://github.com/y3owk1n/oku/compare/v0.14.0...v0.14.1) (2026-10-05)


### Bug Fixes

* **cli:** refuse an unknown subcommand of a group, and say when gc keeps a project it cannot read ([#405](https://github.com/y3owk1n/oku/issues/405)) ([b8eccf6](https://github.com/y3owk1n/oku/commit/b8eccf6025eb3d6e161631bc1e59680fa236a3ae))
* resolve a colon file ref against its list, and clean up after manifest test ([#407](https://github.com/y3owk1n/oku/issues/407)) ([b0fffe6](https://github.com/y3owk1n/oku/commit/b0fffe668f7a2f766bbb4e8ce770a1b311a710b5))

## [0.14.0](https://github.com/y3owk1n/oku/compare/v0.13.0...v0.14.0) (2026-10-04)


### Features

* **infer:** keep a cosign key that a GitHub release holds ([#380](https://github.com/y3owk1n/oku/issues/380)) ([963b269](https://github.com/y3owk1n/oku/commit/963b269ba47dcf4408b3df12c8656c452ddc34b7))
* **infer:** keep the Sigstore signatures of a GitHub release ([#368](https://github.com/y3owk1n/oku/issues/368)) ([40b146a](https://github.com/y3owk1n/oku/commit/40b146a51d93042c77e0cb9225da0e9797f504e3))
* **list:** pin a package's signer in oku.toml ([#369](https://github.com/y3owk1n/oku/issues/369)) ([237f6ea](https://github.com/y3owk1n/oku/commit/237f6eae761ac728278f3405ca45902cef214439))
* **lock:** let [lock] unverified ask before or refuse a first download ([#363](https://github.com/y3owk1n/oku/issues/363)) ([0388cfb](https://github.com/y3owk1n/oku/commit/0388cfb13fa0c5a8025e77000979b239a0637133))
* **lock:** record what each download was checked against and stop on a weaker check ([#361](https://github.com/y3owk1n/oku/issues/361)) ([5a57f8a](https://github.com/y3owk1n/oku/commit/5a57f8acb7a7a29693d852da0a2f1ac15a444c59))
* **osv:** check the packages a build's vendor step installs ([#375](https://github.com/y3owk1n/oku/issues/375)) ([a2d11c2](https://github.com/y3owk1n/oku/commit/a2d11c2a8905472be8314b070e87ffe68e6e849c))
* **osv:** refuse a registry version that OSV lists as malicious ([#371](https://github.com/y3owk1n/oku/issues/371)) ([587bf04](https://github.com/y3owk1n/oku/commit/587bf04cc704a6a4c49438667c1759f0ea51a38a))
* **sigstore:** check cosign signatures made with the developer's key ([#378](https://github.com/y3owk1n/oku/issues/378)) ([1b53cfc](https://github.com/y3owk1n/oku/commit/1b53cfcd2c8f8673b2fb04726dc8b15b7b00821f))
* **sigstore:** check cosign signatures with certificates and cosign's older bundles ([#365](https://github.com/y3owk1n/oku/issues/365)) ([0c7029b](https://github.com/y3owk1n/oku/commit/0c7029b4cb5bc6a999b42d518a7102956a12898b))
* **sigstore:** check Sigstore bundles and GitHub attestations of a release ([#364](https://github.com/y3owk1n/oku/issues/364)) ([cfe99fb](https://github.com/y3owk1n/oku/commit/cfe99fb57ab66bc862337e573dfe4e1aaa950f4e))
* **sigstore:** check the attestations of private repos ([#379](https://github.com/y3owk1n/oku/issues/379)) ([0cd0568](https://github.com/y3owk1n/oku/commit/0cd056813b0b7da394e76852bd086834894da6f1))
* **sigstore:** check the SLSA provenance of a release ([#367](https://github.com/y3owk1n/oku/issues/367)) ([523bb1a](https://github.com/y3owk1n/oku/commit/523bb1aad6c0ed6e1dc187bda34c6ffa416f4053))
* **store:** let oku verify record packages that have no record ([#374](https://github.com/y3owk1n/oku/issues/374)) ([d723efe](https://github.com/y3owk1n/oku/commit/d723efe9b8ecad53842fc67d00dfc8d90d61cb1d))
* **store:** make store paths read-only once oku made them ([#376](https://github.com/y3owk1n/oku/issues/376)) ([f1d8943](https://github.com/y3owk1n/oku/commit/f1d894317b5c922ee47f46de0123940a8f796fc6))
* **store:** record the files of each package and add oku verify ([#370](https://github.com/y3owk1n/oku/issues/370)) ([f35ed01](https://github.com/y3owk1n/oku/commit/f35ed0177f97055ff60aae1aff2047feed6ad06d))


### Bug Fixes

* **approve:** list every platform's commands, refuse a remote local repo ([#395](https://github.com/y3owk1n/oku/issues/395)) ([516d2ae](https://github.com/y3owk1n/oku/commit/516d2aeaa1b622ffc492151a102b2e00cab80bec))
* **cli:** keep list edits when undoing an unfinished change ([#385](https://github.com/y3owk1n/oku/issues/385)) ([315fb1e](https://github.com/y3owk1n/oku/commit/315fb1ecb99e3e22c6cc54f4bbde904d1494a528))
* **cli:** name what went wrong, and keep prompts off stdout ([#400](https://github.com/y3owk1n/oku/issues/400)) ([1585418](https://github.com/y3owk1n/oku/commit/1585418dcb905494365c0a955480dbad83568f1e))
* **cli:** refuse an unsigned artifact under a pinned signer ([#383](https://github.com/y3owk1n/oku/issues/383)) ([616debe](https://github.com/y3owk1n/oku/commit/616debe887766c6bdbd39b739ea2b8e972073799))
* **cli:** say only what oku checked, and keep tokens and files where they belong ([#399](https://github.com/y3owk1n/oku/issues/399)) ([dab39fd](https://github.com/y3owk1n/oku/commit/dab39fdf255dd1eb691c8e4d430220d3dc9a1de7))
* **deps:** clear the last vulnerability findings and check for new ones ([#373](https://github.com/y3owk1n/oku/issues/373)) ([5a07535](https://github.com/y3owk1n/oku/commit/5a075354d7baddace54633139bb8946bb8f97b24))
* **deps:** move grpc, x/crypto and x/mod past their advisories ([#372](https://github.com/y3owk1n/oku/issues/372)) ([2125b95](https://github.com/y3owk1n/oku/commit/2125b95b6b2bdffc9a0252a38624d96c92cf0b2d))
* **expose:** quote paths for cmd and desktop entries, check root inputs ([#393](https://github.com/y3owk1n/oku/issues/393)) ([6229e3a](https://github.com/y3owk1n/oku/commit/6229e3a6c432ba20240cd0847f84d4b47472c528))
* **files:** stop before overwriting a file the user edited ([#392](https://github.com/y3owk1n/oku/issues/392)) ([106c199](https://github.com/y3owk1n/oku/commit/106c1992d74b9f1500da04b6e1f8206fd5151101))
* **gc:** keep what the ledger and running sessions still use ([#389](https://github.com/y3owk1n/oku/issues/389)) ([839ed92](https://github.com/y3owk1n/oku/commit/839ed921dddf1e5189c0e2a335861256f2d488ab))
* **hook:** keep hidden values out of the environment of programs ([#391](https://github.com/y3owk1n/oku/issues/391)) ([7361c8d](https://github.com/y3owk1n/oku/commit/7361c8d87b7d6e87e130c59dc1e85f1242869c39))
* **infer:** read tags, checksums and libc the way their sources write them ([#397](https://github.com/y3owk1n/oku/issues/397)) ([9338eac](https://github.com/y3owk1n/oku/commit/9338eaca7bc5c8db98d92fb801aae67b1db6b774))
* **list:** refuse an oku.toml with an unknown or mistyped key ([#384](https://github.com/y3owk1n/oku/issues/384)) ([ab1dec0](https://github.com/y3owk1n/oku/commit/ab1dec01b06517708c5d4d143ed80b1e97097e9e))
* **list:** write through a symlinked oku.toml and keep its mode ([#387](https://github.com/y3owk1n/oku/issues/387)) ([d460128](https://github.com/y3owk1n/oku/commit/d460128d8aea98d6bbb7f8c9d58e99e8a0b66d2b))
* **resolve:** pick the version a user expects, and infer again for a new one ([#396](https://github.com/y3owk1n/oku/issues/396)) ([51d5d27](https://github.com/y3owk1n/oku/commit/51d5d27dfc82d25adb2790294703f57488d87b9a))
* **sandbox:** run Linux builds as the user with no capabilities ([#382](https://github.com/y3owk1n/oku/issues/382)) ([676c2a3](https://github.com/y3owk1n/oku/commit/676c2a30ca3a852f72bd26d116bd592f4d90c4c7))
* **service:** name the user of a Linux system unit without quotes ([#390](https://github.com/y3owk1n/oku/issues/390)) ([2f39247](https://github.com/y3owk1n/oku/commit/2f392474ce35420d2d06593b6fcb6e5b4f76abef))
* **store:** bound what a download may reach, unpack and replay ([#398](https://github.com/y3owk1n/oku/issues/398)) ([3d9edbf](https://github.com/y3owk1n/oku/commit/3d9edbf1d65ec67d2c7b27731ee16f2e9d98b239))
* **store:** leave nothing half done under a name oku uses ([#386](https://github.com/y3owk1n/oku/issues/386)) ([63f7a8c](https://github.com/y3owk1n/oku/commit/63f7a8cfd88de8e83660ada8864f8f992a104eaf))
* **store:** lint what installs read, and keep what decides gc across a power loss ([#401](https://github.com/y3owk1n/oku/issues/401)) ([2401c65](https://github.com/y3owk1n/oku/commit/2401c655bcd50f9bd49da167d4398dd133bc4ef7))
* **sync:** stop --locked before a download when the version changed ([#388](https://github.com/y3owk1n/oku/issues/388)) ([15e1b6b](https://github.com/y3owk1n/oku/commit/15e1b6b3f8dcd7d481bf8f7ebc442b65ad9068e7))


### Performance Improvements

* **profile:** link a folder once when one package fills it ([#377](https://github.com/y3owk1n/oku/issues/377)) ([f31b0a2](https://github.com/y3owk1n/oku/commit/f31b0a2d237eaa6a109f976cf8c9a9eaa47276ac))


### Documentation

* say what oku does where the docs and the PRD drifted from it ([#403](https://github.com/y3owk1n/oku/issues/403)) ([5978d42](https://github.com/y3owk1n/oku/commit/5978d425ee6e500348c7cd4113b26622fe3e4a67))

## [0.13.0](https://github.com/y3owk1n/oku/compare/v0.12.0...v0.13.0) (2026-09-30)


### Features

* **cli:** add common aliases for commands ([#356](https://github.com/y3owk1n/oku/issues/356)) ([2eb4890](https://github.com/y3owk1n/oku/commit/2eb4890e74bba9dc225c6fff7d2c647ff06ac258))
* **infer:** find the program by the assets' name, per arch, and skip libraries ([#353](https://github.com/y3owk1n/oku/issues/353)) ([2d15965](https://github.com/y3owk1n/oku/commit/2d15965f135dba293a8c22aace64771d5810e31a))
* **infer:** name the programs an inferred manifest leaves out, prefer msvc on Windows ([#355](https://github.com/y3owk1n/oku/issues/355)) ([254d9db](https://github.com/y3owk1n/oku/commit/254d9db35a09849be17812351e1a40ba93967317))
* **infer:** rank plain builds first, read more platform names, refuse setup programs ([#352](https://github.com/y3owk1n/oku/issues/352)) ([ec600f5](https://github.com/y3owk1n/oku/commit/ec600f5142bf6992c29b3a10a535dda28225fe94))
* **infer:** read SHASUMS256.txt and sha256.txt, skip hash files, explain an empty release ([#354](https://github.com/y3owk1n/oku/issues/354)) ([a80b63d](https://github.com/y3owk1n/oku/commit/a80b63de0b8e4a4ea5511b6799b75f50f66abe47))
* **network:** check where oku connects against [network] in config.toml ([#347](https://github.com/y3owk1n/oku/issues/347)) ([ce7564f](https://github.com/y3owk1n/oku/commit/ce7564fc698b70f0af8d54aeff54bbd15a3f0120))
* **trust:** ask before a project installs from a source you have not trusted ([#349](https://github.com/y3owk1n/oku/issues/349)) ([024ee9e](https://github.com/y3owk1n/oku/commit/024ee9efd6b80023fe0dee1a40ad564637274471))
* **trust:** name where a locked package downloads from in the trust question ([#351](https://github.com/y3owk1n/oku/issues/351)) ([b28bdfe](https://github.com/y3owk1n/oku/commit/b28bdfe9ef418f791cd1b92b4c97c433fcee5065))
* **update:** show what changed in an included list and ask before taking it ([#350](https://github.com/y3owk1n/oku/issues/350)) ([9f49310](https://github.com/y3owk1n/oku/commit/9f49310e8d16c08d816b70988451063e33a0f3e3))


### Bug Fixes

* **sandbox:** keep builds from the user's agent sockets and processes ([#357](https://github.com/y3owk1n/oku/issues/357)) ([ae10023](https://github.com/y3owk1n/oku/commit/ae1002350ab682ed6ba074deb4286fe040ff0411))
* **sandbox:** keep Linux builds from the host's unix sockets ([#358](https://github.com/y3owk1n/oku/issues/358)) ([125b690](https://github.com/y3owk1n/oku/commit/125b6905079ec9ae14d501df4c72404a172dea22))
* **sandbox:** keep macOS builds from the clipboard and correct the launchd limit ([#359](https://github.com/y3owk1n/oku/issues/359)) ([3c55e5a](https://github.com/y3owk1n/oku/commit/3c55e5aeabcb582ec1d13d33e0ba18a4d1e1bdad))
* **sandbox:** refuse Linux builds a socket that appears while they run ([#360](https://github.com/y3owk1n/oku/issues/360)) ([9bea17c](https://github.com/y3owk1n/oku/commit/9bea17c042d7691ffed303639e4e19bde947391b))

## [0.12.0](https://github.com/y3owk1n/oku/compare/v0.11.0...v0.12.0) (2026-09-29)


### Features

* **files:** let a text or a template name the files of a package ([#339](https://github.com/y3owk1n/oku/issues/339)) ([0119ffe](https://github.com/y3owk1n/oku/commit/0119ffee2eb9da8cbbf86a2ee768b929d15249dc))
* **host:** check what the machine must have that oku does not install ([#333](https://github.com/y3owk1n/oku/issues/333)) ([d3b4d7e](https://github.com/y3owk1n/oku/commit/d3b4d7edc22040bdc9929a0d3e0d5d263e8f7665))
* **manifest:** let a package name what it needs of the host ([#334](https://github.com/y3owk1n/oku/issues/334)) ([2da6e3a](https://github.com/y3owk1n/oku/commit/2da6e3af87f6a4bb7bf84d1bb7d7af4b88c9fdeb))
* **version:** follow the release the forge marks as latest ([#338](https://github.com/y3owk1n/oku/issues/338)) ([3ae3b4b](https://github.com/y3owk1n/oku/commit/3ae3b4b655c8be3d0bc5215ebda37f5a05dd433e))


### Bug Fixes

* **cli:** keep empty JSON lists as [], and let why --json fail for an unknown name ([#345](https://github.com/y3owk1n/oku/issues/345)) ([8e89dcd](https://github.com/y3owk1n/oku/commit/8e89dcd619eff49577add34e29445cd1fc285b3d))
* **expose:** refuse to remove an app while its system extension is on ([#332](https://github.com/y3owk1n/oku/issues/332)) ([1b73693](https://github.com/y3owk1n/oku/commit/1b736936f8cde7b31ffd69ffb7bf1deb1fb1bba2))
* **host:** count a package that another provides, and shorten long lines ([#336](https://github.com/y3owk1n/oku/issues/336)) ([960f276](https://github.com/y3owk1n/oku/commit/960f276a32da22b747035b3bca01a096166d88b1))
* **infer:** write the same inferred manifest on every host ([#346](https://github.com/y3owk1n/oku/issues/346)) ([a23083b](https://github.com/y3owk1n/oku/commit/a23083b12c8f2a0d7584add1436c8edf2b70a69a))
* **install:** ask for each platform's version that has no release time ([#343](https://github.com/y3owk1n/oku/issues/343)) ([e3185ab](https://github.com/y3owk1n/oku/commit/e3185ab126dc74e977daf9463bb0be0e7e71588a))
* **list:** keep run_as when oku rewrites an entry ([#341](https://github.com/y3owk1n/oku/issues/341)) ([d76b3bb](https://github.com/y3owk1n/oku/commit/d76b3bb7eea75b4579a4f1e511696a648db5fea8))
* **lock:** write the same tag on every machine for per-artifact versions ([#342](https://github.com/y3owk1n/oku/issues/342)) ([dea6e63](https://github.com/y3owk1n/oku/commit/dea6e6390027498dc5c2d6e0dcbe46f756bd2f57))
* **manifest:** refuse a platform value that matches nothing, and check latest and shell by the build's when ([#344](https://github.com/y3owk1n/oku/issues/344)) ([6750d92](https://github.com/y3owk1n/oku/commit/6750d92f78cf66d2112e508b84e7db71e4f3e843))
* **store:** let an app run a program of bin on every OS ([#337](https://github.com/y3owk1n/oku/issues/337)) ([cafb337](https://github.com/y3owk1n/oku/commit/cafb337f4c47cff040e73a7d3e0772abd76e1d40))
* **store:** unpack a pkg that installs a bundle under the bundle's name ([#330](https://github.com/y3owk1n/oku/issues/330)) ([e94443a](https://github.com/y3owk1n/oku/commit/e94443aff40d35b11c68a9fec3941397c1645ff4))


### Documentation

* update ([#340](https://github.com/y3owk1n/oku/issues/340)) ([39f714b](https://github.com/y3owk1n/oku/commit/39f714bed69c07d1d14d0b1713c82a2a72812777))

## [0.11.0](https://github.com/y3owk1n/oku/compare/v0.10.0...v0.11.0) (2026-09-28)


### Features

* **cli:** answer a yes or no question with one key ([#323](https://github.com/y3owk1n/oku/issues/323)) ([c230cef](https://github.com/y3owk1n/oku/commit/c230cefe77c6156e63da3e3474ac1b365af079a8))


### Bug Fixes

* **cli:** mark dry runs, gc removals and config changes ([#327](https://github.com/y3owk1n/oku/issues/327)) ([8b2597c](https://github.com/y3owk1n/oku/commit/8b2597cba2d02088fff06fbf34ba21497caf3f17))
* **cli:** mark notes with ! and show the lock wait as a wait line ([#326](https://github.com/y3owk1n/oku/issues/326)) ([c9f1dde](https://github.com/y3owk1n/oku/commit/c9f1dde737e6ce4f8056936d0a55dfaef7de5970))
* **cli:** name the next step in more errors ([#329](https://github.com/y3owk1n/oku/issues/329)) ([2003706](https://github.com/y3owk1n/oku/commit/2003706f18acf7fc2ffd0da7403e519920b87168))
* **cli:** refuse --json where a command has none, and mark lint lines ([#328](https://github.com/y3owk1n/oku/issues/328)) ([91e56ea](https://github.com/y3owk1n/oku/commit/91e56eacb07b57260f8ff02057be86ca918f2864))
* **git:** fail at once when ssh would ask a question ([#320](https://github.com/y3owk1n/oku/issues/320)) ([d2cb944](https://github.com/y3owk1n/oku/commit/d2cb9440fbb10c7af5f0aab157ac1427f899c0c0))
* **sync:** mark each row with its change, not a check ([#325](https://github.com/y3owk1n/oku/issues/325)) ([0104c5c](https://github.com/y3owk1n/oku/commit/0104c5c2bbebd23dd93d838a46ed342202a5aad4))
* **ui:** drop the carriage return of a CRLF line end in messages ([#322](https://github.com/y3owk1n/oku/issues/322)) ([c56509a](https://github.com/y3owk1n/oku/commit/c56509a866997e17ed04b01b7cb31c92391c2400))
* **ui:** keep the terminal layout under NO_COLOR ([#324](https://github.com/y3owk1n/oku/issues/324)) ([6ea72a1](https://github.com/y3owk1n/oku/commit/6ea72a109ba0c64ce5fb350b5ba940fc26d23982))

## [0.10.0](https://github.com/y3owk1n/oku/compare/v0.9.0...v0.10.0) (2026-09-27)


### Features

* **run:** start a package's app without installing it ([#302](https://github.com/y3owk1n/oku/issues/302)) ([4569ef3](https://github.com/y3owk1n/oku/commit/4569ef35309e011802e25b0ad58d3fdea63495da))


### Bug Fixes

* **doctor:** find the hook line in every PowerShell profile ([#297](https://github.com/y3owk1n/oku/issues/297)) ([fc69db4](https://github.com/y3owk1n/oku/commit/fc69db488f002f6cc02faacfcfedbbdd2ef150a5))
* **download:** keep tokens on the user's hosts, and refuse file and plain http where they leak ([#311](https://github.com/y3owk1n/oku/issues/311)) ([d6bd7dd](https://github.com/y3owk1n/oku/commit/d6bd7dd8d4664bea5553051a16b58e10ae7d2243))
* **env:** ask before a package sets [env], and let exec apply only an allowed project ([#308](https://github.com/y3owk1n/oku/issues/308)) ([9871f99](https://github.com/y3owk1n/oku/commit/9871f99b3c37e5e872ebcf3a30daec5d45e2c92a))
* **files:** keep targets, package links and settings where the list may write ([#310](https://github.com/y3owk1n/oku/issues/310)) ([ac41dab](https://github.com/y3owk1n/oku/commit/ac41dab85462743b23a1a13a40782339d3ac0407))
* **infer:** find a winget MSI's program by its moniker ([#319](https://github.com/y3owk1n/oku/issues/319)) ([9d283fe](https://github.com/y3owk1n/oku/commit/9d283feb2cedca56204cd0b4641a9ee51ca733bb))
* **infer:** keep the repo name for an asset that is another build of the program ([#318](https://github.com/y3owk1n/oku/issues/318)) ([ce36b9a](https://github.com/y3owk1n/oku/commit/ce36b9a48616dbb41c9786536d5f5496255537f6))
* **install:** check release signatures in the install scripts and the action ([#304](https://github.com/y3owk1n/oku/issues/304)) ([4f8fb63](https://github.com/y3owk1n/oku/commit/4f8fb6399827fa1b454de10005a32b2bb751195d))
* **manifest:** refuse a version that cannot name a store directory ([#306](https://github.com/y3owk1n/oku/issues/306)) ([aaeea89](https://github.com/y3owk1n/oku/commit/aaeea89d955bf5147bd2b006ecd50e543c5c3e5e))
* **run:** count and start a Windows program through its spec ([#317](https://github.com/y3owk1n/oku/issues/317)) ([555e89e](https://github.com/y3owk1n/oku/commit/555e89eb1d49e36c3f68c3faa1d4fc1b1b2edc76))
* **sandbox:** keep builds away from the terminal, preferences and temp dir ([#305](https://github.com/y3owk1n/oku/issues/305)) ([1647ddd](https://github.com/y3owk1n/oku/commit/1647dddc2680c21e578bb8db2729bba895020c70))
* **service:** run system services as the user, and keep ProgramData to its owners ([#313](https://github.com/y3owk1n/oku/issues/313)) ([e6ea3df](https://github.com/y3owk1n/oku/commit/e6ea3dfbf73b9b760d565a1221e141d711b5e26c))
* **signature:** bind signatures to their file, version or nightly commit ([#312](https://github.com/y3owk1n/oku/issues/312)) ([ce9ed87](https://github.com/y3owk1n/oku/commit/ce9ed87570a38eaa840774e46b0a9832a7e45efa))
* **store:** keep the steps oku runs itself inside the build ([#307](https://github.com/y3owk1n/oku/issues/307)) ([7cad308](https://github.com/y3owk1n/oku/commit/7cad3089aed3062e1a20ab2f03725a8fee103c35))
* **store:** read a file:// URL with a Windows drive or share ([#316](https://github.com/y3owk1n/oku/issues/316)) ([0856e68](https://github.com/y3owk1n/oku/commit/0856e6817c6987d9c894aacf59b27919f7f1ac05))
* **store:** write the spec a package in the store is missing ([#300](https://github.com/y3owk1n/oku/issues/300)) ([d95159e](https://github.com/y3owk1n/oku/commit/d95159eb565206414e791511fa81367b11f99dcf))
* **ui:** show the control characters of a package's text instead of sending them to the terminal ([#309](https://github.com/y3owk1n/oku/issues/309)) ([acc06a8](https://github.com/y3owk1n/oku/commit/acc06a8057e9fe711e4576efea47da90fa65a118))
* **which:** read the shim spec, so a Windows program is found ([#301](https://github.com/y3owk1n/oku/issues/301)) ([5ac29b8](https://github.com/y3owk1n/oku/commit/5ac29b869c220208211ebf104ecda1642e888705))
* **windows:** link dep DLLs beside the program, and let only Windows run a shim ([#315](https://github.com/y3owk1n/oku/issues/315)) ([8a38a04](https://github.com/y3owk1n/oku/commit/8a38a0453e25d2a907763b3b57470fc4aa5555d0))
* **windows:** start a program's real file, so it finds its DLLs ([#299](https://github.com/y3owk1n/oku/issues/299)) ([5541d6d](https://github.com/y3owk1n/oku/commit/5541d6d9a0aeba9279ed63e7fe68bbb37401780b))


### Performance Improvements

* **search:** read a collection from its archive, and let gc set the cache age ([#303](https://github.com/y3owk1n/oku/issues/303)) ([b796323](https://github.com/y3owk1n/oku/commit/b79632385d13cbc5b299572f99ba474ee466c28a))

## [0.9.0](https://github.com/y3owk1n/oku/compare/v0.8.1...v0.9.0) (2026-09-26)


### Features

* **du:** show how much disk oku uses and where ([#263](https://github.com/y3owk1n/oku/issues/263)) ([ec21e91](https://github.com/y3owk1n/oku/commit/ec21e91cae95e0bef39f7b2f9f1e60208f834bb7))
* **gc:** --cache deletes the downloads no kept store path was made from ([#267](https://github.com/y3owk1n/oku/issues/267)) ([22658b9](https://github.com/y3owk1n/oku/commit/22658b9c60b74ec25aa38a1db464728edc4c3ae4))
* **gc:** --older-than deletes generations by age ([#286](https://github.com/y3owk1n/oku/issues/286)) ([d7501be](https://github.com/y3owk1n/oku/commit/d7501be9cd72d6ee7af400daf3e4140c1b5730e1))
* **gc:** remove the profile of a project that is gone ([#291](https://github.com/y3owk1n/oku/issues/291)) ([289d7cc](https://github.com/y3owk1n/oku/commit/289d7cca9ed9ef5df59a71985196866577727279))
* **profile:** a generation reuses what did not change ([#285](https://github.com/y3owk1n/oku/issues/285)) ([c258b6b](https://github.com/y3owk1n/oku/commit/c258b6b8aecb949a84ec603302b94d203125f7fb))
* **resolve:** ask before taking a version with no release time ([#289](https://github.com/y3owk1n/oku/issues/289)) ([d619bcd](https://github.com/y3owk1n/oku/commit/d619bcda1e1c73705ffeb43d37100aaf0557cda8))
* **resolve:** take only versions older than a minimum release age ([#287](https://github.com/y3owk1n/oku/issues/287)) ([7fa7112](https://github.com/y3owk1n/oku/commit/7fa7112342561ecf2ce5f9df0d0942c4a28e24e6))
* **self:** self update waits for the minimum release age ([#288](https://github.com/y3owk1n/oku/issues/288)) ([a72dee8](https://github.com/y3owk1n/oku/commit/a72dee8c52f7b64a478491d15561381c9fceeaeb))
* **store:** keep one copy of each identical file ([#283](https://github.com/y3owk1n/oku/issues/283)) ([b6da6b0](https://github.com/y3owk1n/oku/commit/b6da6b00f19cd6cf191e4a53e6059b5360add250))


### Bug Fixes

* **forge:** read a registry answer over 32 MB whole ([#278](https://github.com/y3owk1n/oku/issues/278)) ([ab7bd1b](https://github.com/y3owk1n/oku/commit/ab7bd1bb506ff8d6c89a1cb9836b0799d5e60244))
* **generations:** say when gc deleted the generation a line replaced ([#265](https://github.com/y3owk1n/oku/issues/265)) ([293f57a](https://github.com/y3owk1n/oku/commit/293f57a19a3dbb615d1a189e76e07d84d8cdb793))
* **infer:** find each OS's apps, and name them with one app key ([#269](https://github.com/y3owk1n/oku/issues/269)) ([818a3fb](https://github.com/y3owk1n/oku/commit/818a3fbc98214f13d778e3f718a9a9e1746ea5fa))
* **infer:** tell apart the programs of one release, and keep --asset in oku.toml ([#268](https://github.com/y3owk1n/oku/issues/268)) ([7b88c39](https://github.com/y3owk1n/oku/commit/7b88c39b598685fc658a456c61003e1cabe1aa0c))
* **install:** a declined build keeps the locked version ([#290](https://github.com/y3owk1n/oku/issues/290)) ([a613666](https://github.com/y3owk1n/oku/commit/a613666090592cdef430c6bc7a01dbd1ba664334))
* **npm:** find install scripts before asking, so an npm: package asks and builds once ([#266](https://github.com/y3owk1n/oku/issues/266)) ([e569bf5](https://github.com/y3owk1n/oku/commit/e569bf5f5e1fb029e658edd810fd692840c2d14a))
* **npm:** look for install scripts only when oku builds, so sync of a stored build runs no npm ([#272](https://github.com/y3owk1n/oku/issues/272)) ([482247c](https://github.com/y3owk1n/oku/commit/482247ce946128ba4528e22876995d09dff1a259))
* **npm:** print the manifest of an npm: package with no deps ([#282](https://github.com/y3owk1n/oku/issues/282)) ([436aba6](https://github.com/y3owk1n/oku/commit/436aba6a45add81c45a74e31c99c80b7322954fd))
* **windows:** stop a shim's program with it, uninstall while a program runs ([#284](https://github.com/y3owk1n/oku/issues/284)) ([0e23831](https://github.com/y3owk1n/oku/commit/0e238315ea7e2e968d3f1825ee84b4cf2a0a2c64))


### Performance Improvements

* **expose:** place an app or a font as a clone of the store's file ([#292](https://github.com/y3owk1n/oku/issues/292)) ([09039bf](https://github.com/y3owk1n/oku/commit/09039bf908682096c49f233eb9df2aead4df1f2a))
* **forge:** keep an API answer as a header line and a zstd body ([#294](https://github.com/y3owk1n/oku/issues/294)) ([00ab04b](https://github.com/y3owk1n/oku/commit/00ab04bca14ee2c90bc02eb5376d6521494a9b1f))
* **forge:** read the later pages of a release list at once ([#275](https://github.com/y3owk1n/oku/issues/275)) ([7a90d56](https://github.com/y3owk1n/oku/commit/7a90d5650b71096e6c8a4595cbf1faeffc308987))
* **gc:** delete a download that no install has used for two days ([#296](https://github.com/y3owk1n/oku/issues/296)) ([06fdfae](https://github.com/y3owk1n/oku/commit/06fdfae9dcf2a5a4b04860a4bc51441c913871e2))
* **resolve:** ask each version source once per command ([#274](https://github.com/y3owk1n/oku/issues/274)) ([7cc5c02](https://github.com/y3owk1n/oku/commit/7cc5c021d6d3a1fc140c77103a99eba84e95e687))
* **resolve:** read a branch's newest commit without a second fetch ([#273](https://github.com/y3owk1n/oku/issues/273)) ([9ff0ed1](https://github.com/y3owk1n/oku/commit/9ff0ed16199ce952047d407bace1a3008ad3abf8))
* **resolve:** read the newest page of releases first ([#295](https://github.com/y3owk1n/oku/issues/295)) ([8654f0d](https://github.com/y3owk1n/oku/commit/8654f0dafca72ec8e178a2a3c176cbdde86a568d))
* **resolve:** read the tags and a branch of a known host through its API ([#293](https://github.com/y3owk1n/oku/issues/293)) ([a3b6786](https://github.com/y3owk1n/oku/commit/a3b6786bd2d1acb1d99ddd0ed75d67531183a3e9))
* **store:** open each directory of an archive once while unpacking ([#280](https://github.com/y3owk1n/oku/issues/280)) ([686dcca](https://github.com/y3owk1n/oku/commit/686dcca6cf78998d82a8e01a83bb023fad953416))
* **store:** unpack gzip with klauspost and every xz file with internal/xz ([#277](https://github.com/y3owk1n/oku/issues/277)) ([4afad47](https://github.com/y3owk1n/oku/commit/4afad47fcd1f1ce0964362762f1a1cb18eda763b))
* **sync:** work on 16 packages at once, and let outdated follow OKU_PARALLEL ([#276](https://github.com/y3owk1n/oku/issues/276)) ([c752f81](https://github.com/y3owk1n/oku/commit/c752f81e3018489cb951bb14fec943a526e8fa74))


### Documentation

* say that a dry run changes the store and the cache ([#279](https://github.com/y3owk1n/oku/issues/279)) ([ec975b7](https://github.com/y3owk1n/oku/commit/ec975b7135f45dbeb1429bc825825da9d31c1e5e))

## [0.8.1](https://github.com/y3owk1n/oku/compare/v0.8.0...v0.8.1) (2026-09-25)


### Bug Fixes

* **infer:** refuse npm packages with dependencies and pypi packages without their runtime ([#262](https://github.com/y3owk1n/oku/issues/262)) ([2dbedb0](https://github.com/y3owk1n/oku/commit/2dbedb0bd5bd172c6fa44f594b6a9bb49ab5f6a8))
* **shellhook:** clear the paths bash and zsh remember before each prompt ([#260](https://github.com/y3owk1n/oku/issues/260)) ([d121d2c](https://github.com/y3owk1n/oku/commit/d121d2ce131114acaa05919e64bca6932192b4a2))

## [0.8.0](https://github.com/y3owk1n/oku/compare/v0.7.0...v0.8.0) (2026-09-24)


### Features

* **add:** show what an add would do with --plan and print its manifest with --manifest ([#228](https://github.com/y3owk1n/oku/issues/228)) ([cd008d1](https://github.com/y3owk1n/oku/commit/cd008d1871b390b1f4eeaace3a7c3fd2466a3694))
* **add:** take --when and pin for the lock platforms it matches ([#250](https://github.com/y3owk1n/oku/issues/250)) ([2e52133](https://github.com/y3owk1n/oku/commit/2e52133db51be7e771aa3b60cbcd3bc7ee0f82f2))
* **add:** translate Homebrew casks and Scoop manifests into oku manifests ([#229](https://github.com/y3owk1n/oku/issues/229)) ([246c76d](https://github.com/y3owk1n/oku/commit/246c76d250ecb196bef0c76023fd907136399a9f))
* **add:** translate the aqua registry's entry for a repo with aqua: ([#232](https://github.com/y3owk1n/oku/issues/232)) ([a34807e](https://github.com/y3owk1n/oku/commit/a34807e29cc671f83124d4002b504e1a67e65371))
* **add:** translate winget packages with winget: ([#233](https://github.com/y3owk1n/oku/issues/233)) ([96ee6bb](https://github.com/y3owk1n/oku/commit/96ee6bbf9ba9f922b3d7cadd99059f4c236f5390))
* **env:** apply oku.&lt;env&gt;.toml by OKU_ENV and oku.local.toml over a project's list ([#243](https://github.com/y3owk1n/oku/issues/243)) ([f8ebf8f](https://github.com/y3owk1n/oku/commit/f8ebf8ffaf8f03a16a4199266e6b0e4816bcee4b))
* **env:** decrypt secret .env files, and load exec-scoped ones for oku exec only ([#241](https://github.com/y3owk1n/oku/issues/241)) ([670a722](https://github.com/y3owk1n/oku/commit/670a7225f6543480a7946e44b4c77b6aa4f95b51))
* **env:** load .env files with [[env.file]], and allow the ones git tracks ([#240](https://github.com/y3owk1n/oku/issues/240)) ([8fbf7fb](https://github.com/y3owk1n/oku/commit/8fbf7fbb18fc76965285c5e09dd6ede08d5b364c))
* **env:** set variables from [env] in oku.toml and restore them on leave ([#239](https://github.com/y3owk1n/oku/issues/239)) ([9a6a98a](https://github.com/y3owk1n/oku/commit/9a6a98a4d724c2d283e5f9e050a244429bdbe282))
* **forge:** refuse an outside answer oku cannot trust, and pin versioned formats ([#236](https://github.com/y3owk1n/oku/issues/236)) ([4f018ba](https://github.com/y3owk1n/oku/commit/4f018ba8c7af32c0db67b10a03a645dd9fcc69bf))
* **infer:** follow casks whose livecheck block reads fields of a feed ([#256](https://github.com/y3owk1n/oku/issues/256)) ([398c475](https://github.com/y3owk1n/oku/commit/398c4754502dd2aeacabd445d72f61ee4d2c95ab))
* **infer:** read a download's version from its folder when the file names none ([#247](https://github.com/y3owk1n/oku/issues/247)) ([99770c1](https://github.com/y3owk1n/oku/commit/99770c1c56fb4bf0f0ba50f7d710e0136ac51ceb))
* **infer:** read a Scoop manifest from any bucket on GitHub ([#254](https://github.com/y3owk1n/oku/issues/254)) ([679de91](https://github.com/y3owk1n/oku/commit/679de918c38756e209485bcd7fcdd954b31bbdbe))
* **infer:** translate a cask of another Homebrew tap from its Ruby ([#255](https://github.com/y3owk1n/oku/issues/255)) ([74e67d1](https://github.com/y3owk1n/oku/commit/74e67d14b19eae6198ae63031bf6f036b6de5dfd))
* **manifest:** follow a vendor's download URL for new versions ([#225](https://github.com/y3owk1n/oku/issues/225)) ([e825a0a](https://github.com/y3owk1n/oku/commit/e825a0a61fc402054bcd40649ca3dbed87b7b879))
* **manifest:** let a dep take when, so each platform pins its own version ([#252](https://github.com/y3owk1n/oku/issues/252)) ([9f1f46c](https://github.com/y3owk1n/oku/commit/9f1f46c3512efdd0f794064017d7b135546cd5d7))
* **manifest:** let each artifact follow releases or tags on its own ([#230](https://github.com/y3owk1n/oku/issues/230)) ([6a73c54](https://github.com/y3owk1n/oku/commit/6a73c54a84687f61e10f05e2c2b037ac449cd972))
* **manifest:** name the parts of a version for download URLs ([#234](https://github.com/y3owk1n/oku/issues/234)) ([53f9a17](https://github.com/y3owk1n/oku/commit/53f9a17aa855d258ecb47138feda8c72b83e0a1a))
* **store:** download a private GitHub release file through the API ([#253](https://github.com/y3owk1n/oku/issues/253)) ([dfdc982](https://github.com/y3owk1n/oku/commit/dfdc98220fd4de82c2a4f4c10c498e7a1fe61ee9))
* **store:** name the install scripts of an npm package's tree and ask ([#257](https://github.com/y3owk1n/oku/issues/257)) ([48f7c00](https://github.com/y3owk1n/oku/commit/48f7c0089bd23e129487b32bf21ed2f04ac2a8d3))
* **store:** unpack an installer package that ships inside a disk image ([#231](https://github.com/y3owk1n/oku/issues/231)) ([9a81747](https://github.com/y3owk1n/oku/commit/9a8174718fb59e94e07ece370e1aeac6c37c0135))
* **store:** unpack xz files whose filter chain has a BCJ or Delta filter ([#248](https://github.com/y3owk1n/oku/issues/248)) ([deaf2f4](https://github.com/y3owk1n/oku/commit/deaf2f413529ac0b71dbc9e97b49f1986897a977))


### Bug Fixes

* **hook:** set OKU_PROJECT while a project applies, for prompts ([#244](https://github.com/y3owk1n/oku/issues/244)) ([c2514a4](https://github.com/y3owk1n/oku/commit/c2514a4059439d2272751eaddf41a88b0112f0c6))
* **infer:** name the platform an inference is for, and say agents inherit the shell ([#246](https://github.com/y3owk1n/oku/issues/246)) ([2edb250](https://github.com/y3owk1n/oku/commit/2edb250d0cf0ba66753f48cc5dea50083f6f02b4))
* **resolve:** read a Sparkle feed's stable channel and rank items by build ([#235](https://github.com/y3owk1n/oku/issues/235)) ([fed9e0c](https://github.com/y3owk1n/oku/commit/fed9e0cc37e1e121c2acc2b99844959528d2dcf5))
* **store:** count weak, re-exported, lazy and upward library loads in the link check ([#249](https://github.com/y3owk1n/oku/issues/249)) ([3ad4a67](https://github.com/y3owk1n/oku/commit/3ad4a6719dd9a476efd6ba5f561c51c05c06499b))
* **store:** pin pypi wheels for a fixed platform, and share go vendor digests across when ([#251](https://github.com/y3owk1n/oku/issues/251)) ([5ef72d7](https://github.com/y3owk1n/oku/commit/5ef72d7dc780b396c5365280a5935fdb1674e09a))
* **store:** recover from disk images and temp files a killed run left ([#227](https://github.com/y3owk1n/oku/issues/227)) ([b17e8a3](https://github.com/y3owk1n/oku/commit/b17e8a3a923824a539911ae0e02bd0ed2de442ad))
* **store:** refuse a download that is no archive and no program ([#245](https://github.com/y3owk1n/oku/issues/245)) ([70ba1d2](https://github.com/y3owk1n/oku/commit/70ba1d2ff4cf3e518fca8a221d1c04db2207dcfb))


### Documentation

* show recipe refs, update feeds and source checks in the README ([#238](https://github.com/y3owk1n/oku/issues/238)) ([9c8c05d](https://github.com/y3owk1n/oku/commit/9c8c05d400a9360a397ca2060e9257840125c7ac))

## [0.7.0](https://github.com/y3owk1n/oku/compare/v0.6.1...v0.7.0) (2026-09-23)


### Features

* **infer:** expose every program named after the package, and keep --bin on update ([#220](https://github.com/y3owk1n/oku/issues/220)) ([ce1e28e](https://github.com/y3owk1n/oku/commit/ce1e28e6e7bce17a04c19c3fa8a26f7fa73514ab))
* **lock:** let packages fit some platforms without blocking ([#215](https://github.com/y3owk1n/oku/issues/215)) ([edd7e9f](https://github.com/y3owk1n/oku/commit/edd7e9f3b718173e592f5fbc253ad7d503bda3dc))
* **manifest:** let a service and a build step take an array of when tables ([#217](https://github.com/y3owk1n/oku/issues/217)) ([6522094](https://github.com/y3owk1n/oku/commit/65220945b742272827fc95e91fdd02d3b3da45a7))
* **store:** keep build tools off a program's PATH and put its runtime there ([#218](https://github.com/y3owk1n/oku/issues/218)) ([a3e4ddb](https://github.com/y3owk1n/oku/commit/a3e4ddbb0a78d182d957edc41f5ed19546f679d8))


### Bug Fixes

* **infer:** skip checksum files that disagree with GitHub and read AppImage as Linux ([#216](https://github.com/y3owk1n/oku/issues/216)) ([ef76941](https://github.com/y3owk1n/oku/commit/ef769411b110b334c74411374a9c83cda8b7dddd))
* **manifest:** drop signature_url, which lint accepted and nothing read ([#221](https://github.com/y3owk1n/oku/issues/221)) ([b0e700e](https://github.com/y3owk1n/oku/commit/b0e700ec4848633756f2fca886d1ff2b57079516))
* **store:** run pwsh steps in Windows PowerShell when PowerShell 7 is missing ([#212](https://github.com/y3owk1n/oku/issues/212)) ([53c6531](https://github.com/y3owk1n/oku/commit/53c65312ddf8cf1386c850480d9a0687868ef066))


### Documentation

* drop unnecessary text from guides ([#224](https://github.com/y3owk1n/oku/issues/224)) ([056a42f](https://github.com/y3owk1n/oku/commit/056a42f6dece4b63c7378d82efa78255f1e42691))
* **examples:** add manifests for the node, python, go and rust runtimes ([#219](https://github.com/y3owk1n/oku/issues/219)) ([f608ff4](https://github.com/y3owk1n/oku/commit/f608ff41796aa5c1f9f466160bbd75acd6a4b729))
* rewrite the docs into a tutorial, guides, concepts and reference ([#223](https://github.com/y3owk1n/oku/issues/223)) ([3b585f1](https://github.com/y3owk1n/oku/commit/3b585f1e722d64d5c82cc799ce8fb8dbdb79a07a))

## [0.6.1](https://github.com/y3owk1n/oku/compare/v0.6.0...v0.6.1) (2026-09-23)


### Bug Fixes

* **action:** install the release of the tag the action is used by ([#208](https://github.com/y3owk1n/oku/issues/208)) ([e24e647](https://github.com/y3owk1n/oku/commit/e24e647822ed1a5a1d7bea86f12e6d98356ffc78))

## [0.6.0](https://github.com/y3owk1n/oku/compare/v0.5.0...v0.6.0) (2026-09-23)


### Features

* add a GitHub Action that syncs an oku list and puts its tools on PATH ([#187](https://github.com/y3owk1n/oku/issues/187)) ([b1bd5dc](https://github.com/y3owk1n/oku/commit/b1bd5dc579280ef4a6ebe2863401574c6ec8ede8))
* **add:** infer manifests from installers and macOS app bundles ([#161](https://github.com/y3owk1n/oku/issues/161)) ([3b35fff](https://github.com/y3owk1n/oku/commit/3b35fffc1972590b2ae4d9edbae2ba76189dc538))
* build cargo: refs on Windows ([#189](https://github.com/y3owk1n/oku/issues/189)) ([e470550](https://github.com/y3owk1n/oku/commit/e470550ec272faae016aba3ecd3912b38dafda78))
* build Go programs with go: refs, the way go install does ([#184](https://github.com/y3owk1n/oku/issues/184)) ([8e2a7df](https://github.com/y3owk1n/oku/commit/8e2a7df7667bef0f8b5e13cb7bf9a21fad8135f0))
* build go: refs on Windows ([#188](https://github.com/y3owk1n/oku/issues/188)) ([5808372](https://github.com/y3owk1n/oku/commit/580837276ae2f259dcd381f5b7e2646d264e96e2))
* build Rust crates from crates.io with cargo: refs ([#185](https://github.com/y3owk1n/oku/issues/185)) ([e5a2e14](https://github.com/y3owk1n/oku/commit/e5a2e140bc034927d318930a022dabbe1e822bca))
* **cli:** list packages with a newer version in oku outdated ([#186](https://github.com/y3owk1n/oku/issues/186)) ([37876fd](https://github.com/y3owk1n/oku/commit/37876fd1cbcf526b323411450fd2e4faa8cb4b7b))
* **cli:** report files and settings in sync, generations, rollback and list ([#164](https://github.com/y3owk1n/oku/issues/164)) ([b5bdf07](https://github.com/y3owk1n/oku/commit/b5bdf0736d618c91888195b16e1eebf90287c8a1))
* **cli:** run a command with the directory's programs in oku exec ([#199](https://github.com/y3owk1n/oku/issues/199)) ([5ca202d](https://github.com/y3owk1n/oku/commit/5ca202dff7328791f936b9ff1be792467e89abe1))
* **cli:** show the latest release in oku outdated ([#205](https://github.com/y3owk1n/oku/issues/205)) ([0b58070](https://github.com/y3owk1n/oku/commit/0b5807094c066c482286da8cd3e4c7bd84bf4641))
* **cli:** take a version constraint for a runtime ([#193](https://github.com/y3owk1n/oku/issues/193)) ([020effa](https://github.com/y3owk1n/oku/commit/020effa9883885c7084d2a66a89192f7a8741bdb))
* **cli:** take a version range or a prefix for a package ([#197](https://github.com/y3owk1n/oku/issues/197)) ([9e2f4e9](https://github.com/y3owk1n/oku/commit/9e2f4e9d2b2bf9d779702efaec5cdb2f343ad745))
* **completions:** generate completions by running the package ([#155](https://github.com/y3owk1n/oku/issues/155)) ([1ae3874](https://github.com/y3owk1n/oku/commit/1ae387420d0a233ad9c708e6bc88433fbe22b79a))
* **forge:** use the gh CLI's login when GITHUB_TOKEN is not set ([#181](https://github.com/y3owk1n/oku/issues/181)) ([1559317](https://github.com/y3owk1n/oku/commit/1559317dd7643c172332d8aa72264a8d6eea78c3))
* **hook:** load package and oku completions from the shell hook ([#158](https://github.com/y3owk1n/oku/issues/158)) ([0fe3013](https://github.com/y3owk1n/oku/commit/0fe3013e5dda75abbd4b7c245516b80d51c06825))
* install npm packages with dependencies on Windows ([#191](https://github.com/y3owk1n/oku/issues/191)) ([b445f03](https://github.com/y3owk1n/oku/commit/b445f03546b41c07a965c8be879e9486b4c4e18d))
* install pypi: packages on Windows ([#190](https://github.com/y3owk1n/oku/issues/190)) ([abac714](https://github.com/y3owk1n/oku/commit/abac714de4d036eea871fb4d37aa4b429df56219))
* install Python tools from PyPI with pypi: refs ([#183](https://github.com/y3owk1n/oku/issues/183)) ([c2bad74](https://github.com/y3owk1n/oku/commit/c2bad745410ac902c55b8d1cd2e9cc89dd3d7ed2))
* **install:** print the version, detect the hook line and list the next steps ([#159](https://github.com/y3owk1n/oku/issues/159)) ([d809d04](https://github.com/y3owk1n/oku/commit/d809d0438354fd02e3c6cfb61dcd8eb601c48e68))
* **lists:** name the node of npm packages in the list ([#182](https://github.com/y3owk1n/oku/issues/182)) ([fd3d2ec](https://github.com/y3owk1n/oku/commit/fd3d2ec9a6bf430e36be8af3613ce79797b4b399))
* **lists:** place the files and secrets of a list from a repo ([#179](https://github.com/y3owk1n/oku/issues/179)) ([ba3106c](https://github.com/y3owk1n/oku/commit/ba3106cc3d4d7f8e1b1da0582a81509c3e424f24))
* **lists:** resolve a relative path in a remote list inside the same repo ([#178](https://github.com/y3owk1n/oku/issues/178)) ([7d72bf8](https://github.com/y3owk1n/oku/commit/7d72bf82b0cf1a829466d73fc59d8bd6af27287c))
* **lock:** without [lock] platforms every command works for the host alone ([#162](https://github.com/y3owk1n/oku/issues/162)) ([d8c8095](https://github.com/y3owk1n/oku/commit/d8c8095cc4e8addbeafa9734914cb25a58fe97b8))
* **resolve:** check a release file against the digest GitHub reports ([#202](https://github.com/y3owk1n/oku/issues/202)) ([826be9a](https://github.com/y3owk1n/oku/commit/826be9adfdea09d919290cdddea383a145fed97a))
* **self:** keep a nightly build, add --release and --to, link the release notes ([#160](https://github.com/y3owk1n/oku/issues/160)) ([14f8a3f](https://github.com/y3owk1n/oku/commit/14f8a3f7b994a18b91857ee3e52cfa0d7afbd2a5))
* **store:** check a fetch step against a published checksum file ([#204](https://github.com/y3owk1n/oku/issues/204)) ([780eb07](https://github.com/y3owk1n/oku/commit/780eb07a7f26bc3c28d549016d94dc09bface7e2))
* **ui:** a check on every finished line and a done line to close ([#167](https://github.com/y3owk1n/oku/issues/167)) ([e86e5d9](https://github.com/y3owk1n/oku/commit/e86e5d9f457edceae1098761926f5c849f9f6f39))
* **ui:** fit tables to the terminal, print sync rows as they finish, collapse the approval prompt ([#165](https://github.com/y3owk1n/oku/issues/165)) ([73d182d](https://github.com/y3owk1n/oku/commit/73d182d80bd56dfbbad625a41224f64fdc0785fd))


### Bug Fixes

* **add:** limit a one-OS inferred package with when, and say what to type on failure ([#166](https://github.com/y3owk1n/oku/issues/166)) ([1def6a7](https://github.com/y3owk1n/oku/commit/1def6a7456a919f25d52ed87a8f5db4f1b8f00a1))
* **add:** list every asset that fits the host as an alternative ([#163](https://github.com/y3owk1n/oku/issues/163)) ([923fd4c](https://github.com/y3owk1n/oku/commit/923fd4c8d64f8eaf7790021762bf3cadd8fea851))
* check archive links on the unpacked tree and self update's release ([#175](https://github.com/y3owk1n/oku/issues/175)) ([0c5be05](https://github.com/y3owk1n/oku/commit/0c5be055bdaf6de927225011c1040992f995317c))
* **cli:** check a build source named by {{tag}} against GitHub's digest ([#203](https://github.com/y3owk1n/oku/issues/203)) ([1328caf](https://github.com/y3owk1n/oku/commit/1328cafe56baaee665d139111d815c3a7c7870ff))
* **cli:** clearer messages, commands in colour, oku add takes several refs ([#170](https://github.com/y3owk1n/oku/issues/170)) ([dbbc8e1](https://github.com/y3owk1n/oku/commit/dbbc8e1107da5a07e9b81a179a4f18b87621735d))
* **cli:** name a project's runtime relative to the project in its lock ([#192](https://github.com/y3owk1n/oku/issues/192)) ([06eee91](https://github.com/y3owk1n/oku/commit/06eee91284f22c0c5a9945a380ee6e2ab1b21d89))
* **cli:** read a bare version in a dep or a runtime as a prefix ([#201](https://github.com/y3owk1n/oku/issues/201)) ([a8021e3](https://github.com/y3owk1n/oku/commit/a8021e3a9ef01e7878952f712bd9f17b3051084f))
* **forge:** ask GitHub whether an answer changed, and read 100 releases a page ([#177](https://github.com/y3owk1n/oku/issues/177)) ([9f90021](https://github.com/y3owk1n/oku/commit/9f900213287cda3355511ca0256d36c214b40da3))
* **gc:** keep the old build that a killed rebuild left ([#174](https://github.com/y3owk1n/oku/issues/174)) ([7f1c7ed](https://github.com/y3owk1n/oku/commit/7f1c7eda91b6e6aaf09118ff135ca1f11468f442))
* **generations:** compare each generation with the one it replaced ([#171](https://github.com/y3owk1n/oku/issues/171)) ([e76228b](https://github.com/y3owk1n/oku/commit/e76228b7e704512f2035d7092b06c5bb366bcb1d))
* let one oku process change the machine at a time ([#173](https://github.com/y3owk1n/oku/issues/173)) ([b9a5118](https://github.com/y3owk1n/oku/commit/b9a5118e97626c9629c2f6255f81b55c4a6a66f5))
* **manifest:** ignore line endings in a manifest's digest ([#195](https://github.com/y3owk1n/oku/issues/195)) ([853ee39](https://github.com/y3owk1n/oku/commit/853ee39b08f72d72eed5314196617498c5a8cd73))
* **resolve:** read a tag with or without a v as a version ([#198](https://github.com/y3owk1n/oku/issues/198)) ([0d1a5df](https://github.com/y3owk1n/oku/commit/0d1a5df8717336d9b30d43ecd48694997a6e1299))
* **sandbox:** make the filesystem read-only and hide the session on Linux ([#176](https://github.com/y3owk1n/oku/issues/176)) ([3fde7c8](https://github.com/y3owk1n/oku/commit/3fde7c8c228ac83632e3bd3edd62df36310566a4))
* **shellhook:** move oku's directories to the front of PATH ([#200](https://github.com/y3owk1n/oku/issues/200)) ([d7b3808](https://github.com/y3owk1n/oku/commit/d7b3808ec8c96b4deeaeaad1d7d4612c0930021b))
* **status:** hold the other packages' output while oku asks a question ([#168](https://github.com/y3owk1n/oku/issues/168)) ([31c6083](https://github.com/y3owk1n/oku/commit/31c6083d255af9ccc498f16b989de3e85ebe09a6))
* **store:** keep a download that another package of the sync finished ([#196](https://github.com/y3owk1n/oku/issues/196)) ([f6b7433](https://github.com/y3owk1n/oku/commit/f6b7433d690fb5978f2a8e92baa77b6970ec92ad))
* **sync:** name every drifted package in one update command ([#172](https://github.com/y3owk1n/oku/issues/172)) ([8b72b32](https://github.com/y3owk1n/oku/commit/8b72b32692b9a91d5ae5be620d035527d643447b))
* **ui:** fit tables, wraps and help to the terminal, one wait row per package ([#169](https://github.com/y3owk1n/oku/issues/169)) ([1c00dcd](https://github.com/y3owk1n/oku/commit/1c00dcdb3e68d05550dd600305ddaf2fdf104a15))


### Documentation

* bring the README up to date, with real oku add examples ([#207](https://github.com/y3owk1n/oku/issues/207)) ([115886d](https://github.com/y3owk1n/oku/commit/115886d8166aed6cee4a066f9c6ea0a95a13ccb2))
* correct the journeys and the Windows skip of the CLI tests ([#180](https://github.com/y3owk1n/oku/issues/180)) ([c293821](https://github.com/y3owk1n/oku/commit/c293821fa8bf69c2356b08f776ad59724a060bdf))
* **prd:** record D72, completions generated from the download ([#157](https://github.com/y3owk1n/oku/issues/157)) ([41b8bf3](https://github.com/y3owk1n/oku/commit/41b8bf3c9e72dfac5d6588245dcb4ae97007b930))

## [0.5.0](https://github.com/y3owk1n/oku/compare/v0.4.0...v0.5.0) (2026-09-22)


### Features

* **build:** warn when a built file loads a store package outside runtime.deps ([#147](https://github.com/y3owk1n/oku/issues/147)) ([a961bb1](https://github.com/y3owk1n/oku/commit/a961bb1420ff4213d89b0d80e79e4f3e91670844))
* **cli:** colour, tables and clearer messages on a terminal ([#143](https://github.com/y3owk1n/oku/issues/143)) ([4e12f4e](https://github.com/y3owk1n/oku/commit/4e12f4eeac69f368e153d07fcfea716acc375834))
* **cli:** show every installing package, and say more after a change ([#144](https://github.com/y3owk1n/oku/issues/144)) ([b6161fd](https://github.com/y3owk1n/oku/commit/b6161fd465b9935075830fde2aed4d5dfcc8782e))
* **files:** override [vars] per file entry with a vars table ([#141](https://github.com/y3owk1n/oku/issues/141)) ([5eb3da6](https://github.com/y3owk1n/oku/commit/5eb3da60fb7753c648994ac7e3da20818cc64fc2))
* **lock:** pin a build for another platform with all that a build writes ([#136](https://github.com/y3owk1n/oku/issues/136)) ([2ee32de](https://github.com/y3owk1n/oku/commit/2ee32dec29f4e17deb237b121a95a748a3692b67))
* **lock:** pin a package that the host does not install ([#131](https://github.com/y3owk1n/oku/issues/131)) ([63dd455](https://github.com/y3owk1n/oku/commit/63dd45567e01c1aae94a3ef73eec4fb427507ded))
* **lock:** pin other platforms when oku writes the lock ([#128](https://github.com/y3owk1n/oku/issues/128)) ([4fe89ac](https://github.com/y3owk1n/oku/commit/4fe89ac216c71870e009ccb30fa7a55d7e849c78))
* **lock:** pin the npm packages of another platform from this one ([#138](https://github.com/y3owk1n/oku/issues/138)) ([43bed76](https://github.com/y3owk1n/oku/commit/43bed76de9282c1257b7e2e7908252f8c656eacf))
* **manifest:** let a download that is the program itself have a wrapper ([#135](https://github.com/y3owk1n/oku/issues/135)) ([2d9256c](https://github.com/y3owk1n/oku/commit/2d9256c4c635b70ffa3a0b044b0dd5b096c90027))
* **manifest:** match ** in font and man patterns ([#146](https://github.com/y3owk1n/oku/issues/146)) ([db7d6e0](https://github.com/y3owk1n/oku/commit/db7d6e07a1b9c494e0e8bf2dfc448bb61845a4db))
* **npm:** run the install scripts a manifest names, and lint every artifact ([#152](https://github.com/y3owk1n/oku/issues/152)) ([c178c2d](https://github.com/y3owk1n/oku/commit/c178c2dd3139ad19c297b10fcc89f6fc99182dbf))
* **service:** limit a service to some platforms with when ([#133](https://github.com/y3owk1n/oku/issues/133)) ([0a9a8dc](https://github.com/y3owk1n/oku/commit/0a9a8dc898443fa6d15b709ea88da8c7541d1ab1))
* **sync:** build a package again with --rebuild ([#140](https://github.com/y3owk1n/oku/issues/140)) ([abbd2b2](https://github.com/y3owk1n/oku/commit/abbd2b260073da95a2b88409f732d1fe88245c77))
* **sync:** fail with --locked when oku.lock would change ([#130](https://github.com/y3owk1n/oku/issues/130)) ([d61f2ee](https://github.com/y3owk1n/oku/commit/d61f2eea213b94db56ec4b33c4794fbf5eba6556))


### Bug Fixes

* **build:** link man/, isolate needs tools, add bin path, sbin and xcrun cache ([#151](https://github.com/y3owk1n/oku/issues/151)) ([61c1868](https://github.com/y3owk1n/oku/commit/61c186859e6b3593716998dc0a1008a9ed38d3f6))
* **cli:** let which find a global program inside a project ([#153](https://github.com/y3owk1n/oku/issues/153)) ([3efc702](https://github.com/y3owk1n/oku/commit/3efc702f0c700dee63b89acbf8ee61c1b91c2d7a))
* **files:** keep entries of one target that differ by when across lists ([#142](https://github.com/y3owk1n/oku/issues/142)) ([659e104](https://github.com/y3owk1n/oku/commit/659e104b48e08904afbf5606086621f042eb1631))
* **files:** private directories for private files, and a mode change for a secret ([#150](https://github.com/y3owk1n/oku/issues/150)) ([449e62e](https://github.com/y3owk1n/oku/commit/449e62e6dd4e9ce5dd477f093a5dd968bcf0ceab))
* **infer:** pick the asset and checksums that fit, and read more releases ([#145](https://github.com/y3owk1n/oku/issues/145)) ([e4e8a0d](https://github.com/y3owk1n/oku/commit/e4e8a0d81523df26934d2bacedf304d2e3554899))
* **lock:** complete a build entry that lacks a pin ([#139](https://github.com/y3owk1n/oku/issues/139)) ([cc4891a](https://github.com/y3owk1n/oku/commit/cc4891a9e37b7ca379eb011d6f202abd1b9dbb2d))
* **lock:** keep the pins of a build that the store already holds ([#137](https://github.com/y3owk1n/oku/issues/137)) ([2aa3dbe](https://github.com/y3owk1n/oku/commit/2aa3dbe8bf6de335d080585b74f61fd84efa2b3b))
* **npm:** keep the path of this machine out of the lock of an npm package ([#132](https://github.com/y3owk1n/oku/issues/132)) ([827ae87](https://github.com/y3owk1n/oku/commit/827ae871466af23653072da3fdb2496031cc5f5a))
* **service:** report a service that exits right after start ([#148](https://github.com/y3owk1n/oku/issues/148)) ([1eb25b6](https://github.com/y3owk1n/oku/commit/1eb25b69ffdf19bb68f091805dece27ed78de8d4))
* **service:** skip services on a Linux machine that systemd does not run ([#134](https://github.com/y3owk1n/oku/issues/134)) ([934f07a](https://github.com/y3owk1n/oku/commit/934f07a95681999770519d299abbc83983e56f56))

## [0.4.0](https://github.com/y3owk1n/oku/compare/v0.3.0...v0.4.0) (2026-09-21)


### Features

* **build:** give pkg-config the system libraries of macOS ([#117](https://github.com/y3owk1n/oku/issues/117)) ([75e69ba](https://github.com/y3owk1n/oku/commit/75e69ba72409da37e9ba131830a0510115b92fc2))
* **build:** install an npm package with its dependencies, dated ([#95](https://github.com/y3owk1n/oku/issues/95)) ([13cb343](https://github.com/y3owk1n/oku/commit/13cb3438d0f95f17cd2d7bd0ef66fcb1bc09546f))
* **build:** pin a source archive on first download, or read sha256_url ([#116](https://github.com/y3owk1n/oku/issues/116)) ([90074bb](https://github.com/y3owk1n/oku/commit/90074bb97e53165081906aa1776d877c5f775a1c))
* **cli:** say what oku waits for, with bytes and time on a terminal ([#120](https://github.com/y3owk1n/oku/issues/120)) ([961f0ed](https://github.com/y3owk1n/oku/commit/961f0ed699d8070ed013e2ff21771b57cd95f484))
* **files:** place files in the home directory from the list ([#98](https://github.com/y3owk1n/oku/issues/98)) ([efdd5fd](https://github.com/y3owk1n/oku/commit/efdd5fd6491cc1c7cb87a95e478a536a698756a2))
* **files:** place files on Windows with junctions and copies ([#99](https://github.com/y3owk1n/oku/issues/99)) ([fb85a94](https://github.com/y3owk1n/oku/commit/fb85a94565afc7de9d4294206de80050ec38299a))
* **files:** render files from templates and the list's variables ([#100](https://github.com/y3owk1n/oku/issues/100)) ([666a7e0](https://github.com/y3owk1n/oku/commit/666a7e00811c692a45f7f18dca096a0066a0b363))
* **forge:** install from Codeberg and any Gitea or Forgejo server ([#82](https://github.com/y3owk1n/oku/issues/82)) ([301afb8](https://github.com/y3owk1n/oku/commit/301afb825411515c5e70a7d74637723991e49f26))
* **forge:** install from gitlab.com and any GitLab server ([#83](https://github.com/y3owk1n/oku/issues/83)) ([59d7bc1](https://github.com/y3owk1n/oku/commit/59d7bc1b005a8fcae24786bb436cfbc2e50996a9))
* **forge:** read GitHub through one forge interface, and accept github:host/owner/repo ([#81](https://github.com/y3owk1n/oku/issues/81)) ([6e0e37b](https://github.com/y3owk1n/oku/commit/6e0e37b512b8a50f722e9f0b7131d5bd750d2131))
* **infer:** install a command-line tool from the npm registry with npm:name ([#93](https://github.com/y3owk1n/oku/issues/93)) ([e269946](https://github.com/y3owk1n/oku/commit/e2699460a640dc02fda8cd1a921aefef7852ece8))
* **infer:** install from a URL that is the download itself ([#84](https://github.com/y3owk1n/oku/issues/84)) ([7fb5b3f](https://github.com/y3owk1n/oku/commit/7fb5b3f23ddcf4714aa6d17355e8deecfe398140))
* **infer:** read more release layouts, and add --asset and --bin to oku add ([#79](https://github.com/y3owk1n/oku/issues/79)) ([7ddb68a](https://github.com/y3owk1n/oku/commit/7ddb68acdc5071aece86ae027c1a1fab04b834fa))
* **manifest:** add "oku manifest hash" to print a download's checksums ([#92](https://github.com/y3owk1n/oku/issues/92)) ([ebb12e9](https://github.com/y3owk1n/oku/commit/ebb12e976502063279ed962ed2ada6bc80fb42de))
* **manifest:** bump a manifest whose releases are not on github.com ([#88](https://github.com/y3owk1n/oku/issues/88)) ([b1bb927](https://github.com/y3owk1n/oku/commit/b1bb927d97af383303b8d3429d55b2c25515efaf))
* **manifest:** follow the newest commit of a branch with version.from = "git-branch" ([#125](https://github.com/y3owk1n/oku/issues/125)) ([2b4eacb](https://github.com/y3owk1n/oku/commit/2b4eacb0aaf390db7fb7c5d59f3846cf2d99d7b9))
* **manifest:** let a bin entry be a program that oku writes ([#90](https://github.com/y3owk1n/oku/issues/90)) ([93d3dcb](https://github.com/y3owk1n/oku/commit/93d3dcbc52cd2f6d82d331ff6e9bd5a86ae084dd))
* **manifest:** let a font entry be a pattern ([#119](https://github.com/y3owk1n/oku/issues/119)) ([d29d072](https://github.com/y3owk1n/oku/commit/d29d07227081ef80e4cd51e01ee062b7d08d646c))
* **manifest:** let a package hold only files, with data = true ([#108](https://github.com/y3owk1n/oku/issues/108)) ([e1ae0f5](https://github.com/y3owk1n/oku/commit/e1ae0f593c6617d33c9f967bd3c55910a046bb3a))
* **manifest:** let a prebuilt download fill lib, include and share ([#115](https://github.com/y3owk1n/oku/issues/115)) ([5959390](https://github.com/y3owk1n/oku/commit/5959390a7a3880ff2851aa9eaa9098787f96a5df))
* **secrets:** place secrets from sops and age files ([#106](https://github.com/y3owk1n/oku/issues/106)) ([2c009b1](https://github.com/y3owk1n/oku/commit/2c009b1286eaad715a033b23382f172ce4ae3a93))
* **service:** put the profile on a service's PATH, and expand locations ([#113](https://github.com/y3owk1n/oku/issues/113)) ([e8330cc](https://github.com/y3owk1n/oku/commit/e8330cc3c52d7d93996eac35216f701537cfeb7a))
* **settings:** restart the Dock when one of its settings changed ([#102](https://github.com/y3owk1n/oku/issues/102)) ([9d5879e](https://github.com/y3owk1n/oku/commit/9d5879e7f70fbe86202b09a272849335090f0a09))
* **settings:** set dconf keys on Linux with [dconf] ([#104](https://github.com/y3owk1n/oku/issues/104)) ([25af82d](https://github.com/y3owk1n/oku/commit/25af82dcaf1008cf0a901a64ef1368ef799d9273))
* **settings:** set macOS preferences from the list with [defaults] ([#101](https://github.com/y3owk1n/oku/issues/101)) ([516a5ed](https://github.com/y3owk1n/oku/commit/516a5ed3e4261837f1513a8b57475aa04c44d300))
* **settings:** set macOS preferences of this one Mac ([#110](https://github.com/y3owk1n/oku/issues/110)) ([2df27bf](https://github.com/y3owk1n/oku/commit/2df27bf11e0d2672e603917e9127c3475808a327))
* **settings:** set registry values on Windows with [registry] ([#103](https://github.com/y3owk1n/oku/issues/103)) ([43d7557](https://github.com/y3owk1n/oku/commit/43d7557d4f0fde1253f2223a8267cfe00fefc7da))
* **sync:** add --dry-run to sync and update ([#109](https://github.com/y3owk1n/oku/issues/109)) ([cb279c1](https://github.com/y3owk1n/oku/commit/cb279c1d4dfae03a363cc2f72a88b47380fa43ee))
* **sync:** reuse downloads after a stopped run, share dep lookups, quiet the inferred manifest ([#122](https://github.com/y3owk1n/oku/issues/122)) ([943038c](https://github.com/y3owk1n/oku/commit/943038ca07213835aea741a0833b6c4434ff235e))
* **sync:** undo a change that fails partway, and check before the first step ([#97](https://github.com/y3owk1n/oku/issues/97)) ([4ece0bb](https://github.com/y3owk1n/oku/commit/4ece0bb6d2e415b7c1b982fc0731ce79a5f36c08))
* **version:** follow the versions of an npm package, and check its sha512 ([#91](https://github.com/y3owk1n/oku/issues/91)) ([e4ba9ba](https://github.com/y3owk1n/oku/commit/e4ba9ba2f704440680534eb5445bda863888321d))


### Bug Fixes

* **env:** add {{pkg}} so an artifact's [env] can name its own files ([#94](https://github.com/y3owk1n/oku/issues/94)) ([e550a99](https://github.com/y3owk1n/oku/commit/e550a997df5d3aed425c282250530ae389b26d9a))
* **forge:** list the releases of a repo whose releases have many assets ([#85](https://github.com/y3owk1n/oku/issues/85)) ([5ce2009](https://github.com/y3owk1n/oku/commit/5ce2009575ec443b437897aab6bcd8f068519ad6))
* **infer:** pick the command line build and the checksums of its own OS ([#118](https://github.com/y3owk1n/oku/issues/118)) ([7c2158b](https://github.com/y3owk1n/oku/commit/7c2158b0e731436fb8dfa258951a1b079a9e9584))
* **npm:** read a relative runtimes.node from the config directory ([#114](https://github.com/y3owk1n/oku/issues/114)) ([b4abf9a](https://github.com/y3owk1n/oku/commit/b4abf9a15aee9265d3a1a66cc0d830c41e869409))
* **resolve:** never pick a prerelease such as 1.27rc1 as the newest version ([#123](https://github.com/y3owk1n/oku/issues/123)) ([5c25ca9](https://github.com/y3owk1n/oku/commit/5c25ca915ae0fe3f3057bce7900b0d0868357ba0))
* **self:** download the nightly build again when its url served an older one ([#126](https://github.com/y3owk1n/oku/issues/126)) ([30bce21](https://github.com/y3owk1n/oku/commit/30bce2149ce9b2580f21aeb0861dcc19dc4a58bc))
* **service:** wait for the old program to exit before loading a service again ([#124](https://github.com/y3owk1n/oku/issues/124)) ([c96c5ed](https://github.com/y3owk1n/oku/commit/c96c5ede08684fc5bc7002f5491e8326007314b3))
* **store:** keep the file times of an archive when unpacking it ([#111](https://github.com/y3owk1n/oku/issues/111)) ([8d0902a](https://github.com/y3owk1n/oku/commit/8d0902a6871ae090ed241f5799867011c254017d))
* **store:** send the host's token with the downloads of a private repo ([#87](https://github.com/y3owk1n/oku/issues/87)) ([c6eb038](https://github.com/y3owk1n/oku/commit/c6eb038f39c8cb7fceb59ba25c3f4b93f08c008b))
* **sync:** read an included list on this machine as it is ([#107](https://github.com/y3owk1n/oku/issues/107)) ([bf06a7e](https://github.com/y3owk1n/oku/commit/bf06a7e539c3c9ae8db6034083401e2b4648b27f))
* **version:** compare a number in a version suffix as a number ([#112](https://github.com/y3owk1n/oku/issues/112)) ([e384a9a](https://github.com/y3owk1n/oku/commit/e384a9a4046e9807779777339a8c5dedf1509975))


### Performance Improvements

* **sync:** install packages in parallel and skip checks the lock already made ([#127](https://github.com/y3owk1n/oku/issues/127)) ([b469611](https://github.com/y3owk1n/oku/commit/b46961181bf745bce7b25871527f0011dc768030))


### Documentation

* **prd:** add behaviours B112 to B121, each with a test named after it ([#89](https://github.com/y3owk1n/oku/issues/89)) ([8573bb3](https://github.com/y3owk1n/oku/commit/8573bb3ad90083188918ffac70cf29baa6352858))
* **prd:** let the list set up home files and per-user settings ([#96](https://github.com/y3owk1n/oku/issues/96)) ([4e30336](https://github.com/y3owk1n/oku/commit/4e303369b50231a5af1a82f04f542b100753266b))
* **prd:** plan secrets from sops and age files as build step 16 ([#105](https://github.com/y3owk1n/oku/issues/105)) ([c1aa83a](https://github.com/y3owk1n/oku/commit/c1aa83acc440a85f9b371db240ca68a23d784db5))
* **readme:** cover home files, templates, secrets, settings and dry runs ([#121](https://github.com/y3owk1n/oku/issues/121)) ([e95c7ec](https://github.com/y3owk1n/oku/commit/e95c7ec92c83064e1ee8dbef62aee17939813032))

## [0.3.0](https://github.com/y3owk1n/oku/compare/v0.2.2...v0.3.0) (2026-09-20)


### Features

* **self:** support nightly builds for oku itself via install script or self update ([#76](https://github.com/y3owk1n/oku/issues/76)) ([eb98eac](https://github.com/y3owk1n/oku/commit/eb98eac1020c7b5032308a5e7861118ab34d70f4))
* **version:** follow a moving tag such as nightly ([#74](https://github.com/y3owk1n/oku/issues/74)) ([093395c](https://github.com/y3owk1n/oku/commit/093395cdec37b10476e77041bd10807ad5bc48f0))


### Bug Fixes

* **self:** upload the nightly files before the tag moves ([#78](https://github.com/y3owk1n/oku/issues/78)) ([ac04e91](https://github.com/y3owk1n/oku/commit/ac04e91698c6fe0128620533d7f32cbf04d7f1b8))
* **version:** date a moving tag's version from its commit ([#77](https://github.com/y3owk1n/oku/issues/77)) ([bed5770](https://github.com/y3owk1n/oku/commit/bed5770fb9d1361ea1c97ffc74ff8a88b54dbe0b))

## [0.2.2](https://github.com/y3owk1n/oku/compare/v0.2.1...v0.2.2) (2026-09-20)


### Bug Fixes

* **hook:** stop asking for a sync when the lock holds relative refs ([#72](https://github.com/y3owk1n/oku/issues/72)) ([074b88a](https://github.com/y3owk1n/oku/commit/074b88ae28026210d6e130f8fe1b2f56960b9b61))

## [0.2.1](https://github.com/y3owk1n/oku/compare/v0.2.0...v0.2.1) (2026-09-20)


### Bug Fixes

* **refs:** store a file inside the project as a relative ref ([#70](https://github.com/y3owk1n/oku/issues/70)) ([28a3d14](https://github.com/y3owk1n/oku/commit/28a3d149b8fb838e933b9adfa0ce0d7905b5123c))

## [0.2.0](https://github.com/y3owk1n/oku/compare/v0.1.0...v0.2.0) (2026-09-20)


### Features

* **hook:** make one hook line the whole shell setup ([#65](https://github.com/y3owk1n/oku/issues/65)) ([d43d490](https://github.com/y3owk1n/oku/commit/d43d490c83bb72c1c4646ebf0ab35952142b9a52))


### Bug Fixes

* **sandbox:** let builds read the store on newer macOS ([#67](https://github.com/y3owk1n/oku/issues/67)) ([f33fa16](https://github.com/y3owk1n/oku/commit/f33fa163512b7b4cca196dff4ed5455347aface8))

## [0.1.0](https://github.com/y3owk1n/oku/compare/v0.0.0...v0.1.0) (2026-09-20)


### Features

* **build:** add vendor steps with a pinned download ([#24](https://github.com/y3owk1n/oku/issues/24)) ([a2c441b](https://github.com/y3owk1n/oku/commit/a2c441bb80cb33bb3ed514e432aa66e83a7e9332))
* **build:** apply patches with a patch step ([#55](https://github.com/y3owk1n/oku/issues/55)) ([f481fed](https://github.com/y3owk1n/oku/commit/f481fed6583473c5d88f62a538236c13314fb320))
* **build:** build packages from source, with approval ([#20](https://github.com/y3owk1n/oku/issues/20)) ([359b024](https://github.com/y3owk1n/oku/commit/359b0247793c4af66a877e6eea202f168ea12f52))
* **cache:** share built packages through signed caches ([#37](https://github.com/y3owk1n/oku/issues/37)) ([9c2a2d5](https://github.com/y3owk1n/oku/commit/9c2a2d53237112fca73dbfe8d05f1e1f6a61841d))
* **cli:** add gc ([#14](https://github.com/y3owk1n/oku/issues/14)) ([214a3f2](https://github.com/y3owk1n/oku/commit/214a3f2ace75790ed7f037dfe03baf3c7e08a45b))
* **cli:** add generations and rollback ([#13](https://github.com/y3owk1n/oku/issues/13)) ([ebc3196](https://github.com/y3owk1n/oku/commit/ebc3196059ce1c268ebdd5d99e5538a6ce9af112))
* **cli:** add manifest test and info, fix leaked build dirs ([#25](https://github.com/y3owk1n/oku/issues/25)) ([d4b6262](https://github.com/y3owk1n/oku/commit/d4b62621e1a2b0e9bcc308509e19e0b9fed3fdf4))
* **cli:** add module skeleton and platform detection ([#1](https://github.com/y3owk1n/oku/issues/1)) ([240b8bd](https://github.com/y3owk1n/oku/commit/240b8bda1d55eaf6e41925d7ce8c9f4bbe7fc24f))
* **cli:** add per-project lists ([#27](https://github.com/y3owk1n/oku/issues/27)) ([b3a9bb5](https://github.com/y3owk1n/oku/commit/b3a9bb54d33848f84540be57388a1848b9e6996c))
* **cli:** add sync and update, and start the user docs ([#8](https://github.com/y3owk1n/oku/issues/8)) ([952da0e](https://github.com/y3owk1n/oku/commit/952da0e314453f611e33b288be627bc5baf45b0b))
* **cli:** add, remove, list and self uninstall ([#4](https://github.com/y3owk1n/oku/issues/4)) ([7c99877](https://github.com/y3owk1n/oku/commit/7c99877b39ca1318f8346e2dbe831485f8b8aaa0))
* **cli:** print data as JSON with --json ([#54](https://github.com/y3owk1n/oku/issues/54)) ([125815a](https://github.com/y3owk1n/oku/commit/125815a0aa0251cc13420b8fdba4dbe9f75b37d4))
* **cli:** set up a machine from a published list ([#10](https://github.com/y3owk1n/oku/issues/10)) ([eeb75ab](https://github.com/y3owk1n/oku/commit/eeb75ab14a382d42205d1bafce1dc418306ac39e))
* **deps:** install dependencies and link builds against them ([#21](https://github.com/y3owk1n/oku/issues/21)) ([dbef7b1](https://github.com/y3owk1n/oku/commit/dbef7b1fc7a0afd119dcce41d39b477ecdb2fa01))
* **doctor:** check the setup and say what to fix ([#53](https://github.com/y3owk1n/oku/issues/53)) ([d898309](https://github.com/y3owk1n/oku/commit/d8983095662a0fe27722b9697d20223f58a541f4))
* **expose:** install apps and fonts, tracked in a ledger ([#30](https://github.com/y3owk1n/oku/issues/30)) ([f034153](https://github.com/y3owk1n/oku/commit/f034153d724deb88ad356dea8e2a7556b4cfda70))
* **hook:** activate an allowed project from the shell ([#28](https://github.com/y3owk1n/oku/issues/28)) ([671bb74](https://github.com/y3owk1n/oku/commit/671bb7473901acf116028f6d121394a67e8cdb7d))
* **hook:** apply a project's environment in PowerShell ([#45](https://github.com/y3owk1n/oku/issues/45)) ([a53e215](https://github.com/y3owk1n/oku/commit/a53e215cbf4c717403d5a0bea1550193fb99c4f5))
* **infer:** install from a GitHub repo that has no manifest ([#16](https://github.com/y3owk1n/oku/issues/16)) ([5f12418](https://github.com/y3owk1n/oku/commit/5f1241860719374e2555dd24a247166885e54e43))
* **list:** add include and when to oku.toml ([#9](https://github.com/y3owk1n/oku/issues/9)) ([8ed9a7f](https://github.com/y3owk1n/oku/commit/8ed9a7fe8cb9ee52563295013568786f43d45936))
* **lock:** write oku.toml and oku.lock on add and remove ([#7](https://github.com/y3owk1n/oku/issues/7)) ([0b2e131](https://github.com/y3owk1n/oku/commit/0b2e13162e8079cd41d2482de24743525129c8e2))
* **manifest:** add lint and bump ([#18](https://github.com/y3owk1n/oku/issues/18)) ([68c4b36](https://github.com/y3owk1n/oku/commit/68c4b3696d85f113084163b07ee19ec9d6d3662e))
* **manifest:** parse and validate package manifests ([#2](https://github.com/y3owk1n/oku/issues/2)) ([483b357](https://github.com/y3owk1n/oku/commit/483b35772a711ab55d46b007e40710f421ebaa4a))
* **ref:** install from https, github and git refs ([#6](https://github.com/y3owk1n/oku/issues/6)) ([6ec9c23](https://github.com/y3owk1n/oku/commit/6ec9c230f648030b8908b52848137bb81c9f21c2))
* **release:** build the release key into oku ([#63](https://github.com/y3owk1n/oku/issues/63)) ([1c7e7de](https://github.com/y3owk1n/oku/commit/1c7e7de934fba1bdb0fcd414e4e2b9a5e8ccaef1))
* **release:** self update, install scripts and signed releases ([#59](https://github.com/y3owk1n/oku/issues/59)) ([0d4f09c](https://github.com/y3owk1n/oku/commit/0d4f09c191e466a3c3153b1db3aae4207a141e60))
* **resolve:** discover versions from releases and tags ([#12](https://github.com/y3owk1n/oku/issues/12)) ([d728520](https://github.com/y3owk1n/oku/commit/d7285205e473bd9eb27acb033874033ae126b75d))
* **sandbox:** run build commands without network or home ([#23](https://github.com/y3owk1n/oku/issues/23)) ([e8fdb2a](https://github.com/y3owk1n/oku/commit/e8fdb2aec99dc9152b9765b4e483c49234e72a18))
* **service:** run package services with launchd and systemd ([#33](https://github.com/y3owk1n/oku/issues/33)) ([aaa3627](https://github.com/y3owk1n/oku/commit/aaa3627b49341c241706ceb399da00387c89cb2f))
* **setup:** create a shared store root with oku setup --system ([#34](https://github.com/y3owk1n/oku/issues/34)) ([e903ca4](https://github.com/y3owk1n/oku/commit/e903ca4bbeb5006f888b4e051be691d5b6f90c89))
* **shell:** open a shell with packages on PATH and install nothing ([#40](https://github.com/y3owk1n/oku/issues/40)) ([3f18109](https://github.com/y3owk1n/oku/commit/3f18109fd5df0f179f0e606ad73c267d7c20ea90))
* **source:** add sources, alias refs and search ([#17](https://github.com/y3owk1n/oku/issues/17)) ([a82be53](https://github.com/y3owk1n/oku/commit/a82be536c8e9d4ccf3119d386e66db246ca679bc))
* **store:** realize artifacts into the store ([#3](https://github.com/y3owk1n/oku/issues/3)) ([002828c](https://github.com/y3owk1n/oku/commit/002828c2c739c00b9559002ab74a93124dc7b8c6))
* **store:** unpack 7z downloads ([#57](https://github.com/y3owk1n/oku/issues/57)) ([7f5b889](https://github.com/y3owk1n/oku/commit/7f5b889a80e5f53bff37d97c555d147958567c88))
* **store:** unpack msi downloads on Windows ([#48](https://github.com/y3owk1n/oku/issues/48)) ([972e2b3](https://github.com/y3owk1n/oku/commit/972e2b3cebcee9c47a6d4882952e5ae425fa6f31))
* **store:** unpack xz, zst, deb, rpm, dmg and pkg ([#31](https://github.com/y3owk1n/oku/issues/31)) ([d508a46](https://github.com/y3owk1n/oku/commit/d508a462afe7f4bbebf65e002d73bf64f85c191b))
* **system:** install apps, fonts and services for the whole machine ([#35](https://github.com/y3owk1n/oku/issues/35)) ([00619a9](https://github.com/y3owk1n/oku/commit/00619a9f151791809bd457f4913029e3418eaf52))
* **trust:** verify artifacts against a manifest's signing key ([#38](https://github.com/y3owk1n/oku/issues/38)) ([06ca0e6](https://github.com/y3owk1n/oku/commit/06ca0e67f64b164195db6f941d62fc903b2511a7))
* **windows:** build packages from source ([#47](https://github.com/y3owk1n/oku/issues/47)) ([7ee5d97](https://github.com/y3owk1n/oku/commit/7ee5d972adcd1d4c63f4b7ddf2671906d2cee4ef))
* **windows:** delete the running oku.exe on uninstall ([#46](https://github.com/y3owk1n/oku/issues/46)) ([21d1f66](https://github.com/y3owk1n/oku/commit/21d1f665e38c25c533b0482e8864b1242e4182f6))
* **windows:** expose apps and fonts for the current user ([#49](https://github.com/y3owk1n/oku/issues/49)) ([87e903a](https://github.com/y3owk1n/oku/commit/87e903a47212ac518aca84f5bd11743aa7706fee))
* **windows:** run profiles through shims and a junction ([#44](https://github.com/y3owk1n/oku/issues/44)) ([40a4105](https://github.com/y3owk1n/oku/commit/40a4105d589a958a9a01ed5afd7a571e0212a395))
* **windows:** run services as scheduled tasks ([#50](https://github.com/y3owk1n/oku/issues/50)) ([b51419e](https://github.com/y3owk1n/oku/commit/b51419e0c2e5395947c99f795acebaadf427b827))
* **windows:** system scope for apps, fonts and services ([#58](https://github.com/y3owk1n/oku/issues/58)) ([cf86517](https://github.com/y3owk1n/oku/commit/cf865172b7fc0fe332b9ff10b0b891892b5a3f24))


### Bug Fixes

* **infer:** match release assets named x86_64 ([#42](https://github.com/y3owk1n/oku/issues/42)) ([ef31385](https://github.com/y3owk1n/oku/commit/ef31385fc342b4b0f5765b24a8e567fed20477ac))
* **sandbox:** detect hosts that allow a user namespace but no mounts ([#43](https://github.com/y3owk1n/oku/issues/43)) ([822e785](https://github.com/y3owk1n/oku/commit/822e785b778e0848d0f81220f45b36498aaae864))


### Documentation

* **prd:** record the design that build step 10 settled ([#39](https://github.com/y3owk1n/oku/issues/39)) ([fda9548](https://github.com/y3owk1n/oku/commit/fda95489781de5fd89f1177e3e3c02ec7f5765cc))
* **prd:** record the design that build step 2 settled ([#11](https://github.com/y3owk1n/oku/issues/11)) ([5c05abe](https://github.com/y3owk1n/oku/commit/5c05abe6b995dfdefefa2c464cec4b200fc35636))
* **prd:** record the design that build step 3 settled ([#15](https://github.com/y3owk1n/oku/issues/15)) ([7a3c825](https://github.com/y3owk1n/oku/commit/7a3c82522dab36be3cf3e8dbd22bc9b5ebfd161c))
* **prd:** record the design that build step 4 settled ([#19](https://github.com/y3owk1n/oku/issues/19)) ([4a0f691](https://github.com/y3owk1n/oku/commit/4a0f691811f8e2e567bfe21f4f0957c275b30d57))
* **prd:** record the design that build step 5 settled ([#22](https://github.com/y3owk1n/oku/issues/22)) ([6b3fd4a](https://github.com/y3owk1n/oku/commit/6b3fd4af3e81674dd3a55f8e5c2c9bccecd53ed8))
* **prd:** record the design that build step 6 settled ([#26](https://github.com/y3owk1n/oku/issues/26)) ([9a5ef55](https://github.com/y3owk1n/oku/commit/9a5ef5511ea6269806418a31e1803e33f9359caa))
* **prd:** record the design that build step 7 settled ([#29](https://github.com/y3owk1n/oku/issues/29)) ([eb74183](https://github.com/y3owk1n/oku/commit/eb7418379966e96209a87d94fde5cbb286454939))
* **prd:** record the design that build step 8 settled ([#36](https://github.com/y3owk1n/oku/issues/36)) ([344ba77](https://github.com/y3owk1n/oku/commit/344ba772b10131df2aa759ccbc540d570fc7ee84))
* **prd:** record the design that build step 9 settled ([#51](https://github.com/y3owk1n/oku/issues/51)) ([aa319ad](https://github.com/y3owk1n/oku/commit/aa319adc23d3afa0a9cd0e516c38180f1a9deb47))
* **prd:** rewrap a paragraph of D50 to 80 columns ([#52](https://github.com/y3owk1n/oku/issues/52)) ([ff640c6](https://github.com/y3owk1n/oku/commit/ff640c6b96e8970492467eb95f8c3df5942d9165))
* record what build step 1 delivers ([#5](https://github.com/y3owk1n/oku/issues/5)) ([dee1d2e](https://github.com/y3owk1n/oku/commit/dee1d2e8a810c2da4598a5a054714467bc54d23d))
* write a front page README and bring the docs up to date ([#64](https://github.com/y3owk1n/oku/issues/64)) ([1c87144](https://github.com/y3owk1n/oku/commit/1c87144dffe4d4f9b312104b019e4b4a89f01dbf))

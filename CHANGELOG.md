# Changelog

## [1.8.1](https://github.com/sunggun-yu/envp/compare/v1.8.0...v1.8.1) (2026-12-19)


### Bug Fixes

* **cmd:** stop add from setting a default profile ([#220](https://github.com/sunggun-yu/envp/issues/220)) ([663952e](https://github.com/sunggun-yu/envp/commit/663952e903cebd191fba934943f9163e4b494701))
* **config:** keep the schema modeline on save ([#219](https://github.com/sunggun-yu/envp/issues/219)) ([d647f3e](https://github.com/sunggun-yu/envp/commit/d647f3e18f2c268b1f1e818f2c43cb466bb874ed))

## [1.8.0](https://github.com/sunggun-yu/envp/compare/v1.7.1...v1.8.0) (2026-12-18)


### Features

* add a JSON Schema for the config file ([#213](https://github.com/sunggun-yu/envp/issues/213)) ([5649de7](https://github.com/sunggun-yu/envp/commit/5649de7ae653019e0224cbda1234064ae3f9cb46))
* **cmd:** select the config with --config and ENVP_CONFIG ([#209](https://github.com/sunggun-yu/envp/issues/209)) ([cc810f3](https://github.com/sunggun-yu/envp/commit/cc810f3e75fcb53be137a2d487e371eff094b2f3))

## [1.7.1](https://github.com/sunggun-yu/envp/compare/v1.7.0...v1.7.1) (2026-12-18)


### Bug Fixes

* **config:** keep values intact on load ([#211](https://github.com/sunggun-yu/envp/issues/211)) ([03daa20](https://github.com/sunggun-yu/envp/commit/03daa20e673a94664f68e385fe40cb8884364f39))

## [1.7.0](https://github.com/sunggun-yu/envp/compare/v1.6.0...v1.7.0) (2026-12-18)


### Features

* **cmd:** add delete --yes for non-interactive use ([#186](https://github.com/sunggun-yu/envp/issues/186)) ([3a8d274](https://github.com/sunggun-yu/envp/commit/3a8d274cf2185500204419d3860ea7739c1eb725))
* **cmd:** deprecate default profile and envp use ([#189](https://github.com/sunggun-yu/envp/issues/189)) ([9977cab](https://github.com/sunggun-yu/envp/commit/9977cab2fdc789f789a776b314bbc5f3cd5318ca))


### Bug Fixes

* **cmd:** don't rewrite configs with anchors or comments ([#187](https://github.com/sunggun-yu/envp/issues/187)) ([a8d84e0](https://github.com/sunggun-yu/envp/commit/a8d84e0883698e5144ead295ae9c3de554990d2c))
* **cmd:** exit with the command's exit code ([#183](https://github.com/sunggun-yu/envp/issues/183)) ([ea37cb4](https://github.com/sunggun-yu/envp/commit/ea37cb45aa01446c5d233fe0018d611a2bbcae7c))
* **cmd:** print command output on stdout ([#173](https://github.com/sunggun-yu/envp/issues/173)) ([98b9e31](https://github.com/sunggun-yu/envp/commit/98b9e315a982d7debe93332410729ed25d27d03e))
* **config:** keep -e values that contain = ([#184](https://github.com/sunggun-yu/envp/issues/184)) ([8f96b9a](https://github.com/sunggun-yu/envp/commit/8f96b9a922b5e2af98702b7e80968b6de600bc1d))
* **deps:** patch Go toolchain and dependencies ([#170](https://github.com/sunggun-yu/envp/issues/170)) ([6fa435b](https://github.com/sunggun-yu/envp/commit/6fa435b26e96bd89fdeb076cefa313114329a393))
* **shell:** keep whitespace in env values ([#185](https://github.com/sunggun-yu/envp/issues/185)) ([a67c1ee](https://github.com/sunggun-yu/envp/commit/a67c1ee6114c020f22da40bce0a6ab76ed6bfcc9))

## [1.6.0](https://github.com/sunggun-yu/envp/compare/v1.5.0...v1.6.0) (2024-12-30)


### Features

* adding option for skipping init-script ([#141](https://github.com/sunggun-yu/envp/issues/141)) ([4dd317f](https://github.com/sunggun-yu/envp/commit/4dd317f9ad45297da33d6eef140c35b4dd574b83)), closes [#140](https://github.com/sunggun-yu/envp/issues/140)

## [1.5.0](https://github.com/sunggun-yu/envp/compare/v1.4.0...v1.5.0) (2024-02-21)


### Features

* indicator for nested profile ([25caa08](https://github.com/sunggun-yu/envp/commit/25caa08cd90917dfcb68a5a5e1041ecb8c900271))

## [1.4.0](https://github.com/sunggun-yu/envp/compare/v1.3.2...v1.4.0) (2023-11-22)


### Features

* Add support for multiple init-script ([#101](https://github.com/sunggun-yu/envp/issues/101)) ([b27a0cd](https://github.com/sunggun-yu/envp/commit/b27a0cd986f1f4e497b64b20fc12f2050855e313))

## [1.3.2](https://github.com/sunggun-yu/envp/compare/v1.3.1...v1.3.2) (2023-11-21)


### Bug Fixes

* parseEnvs for expanding env and shell subst ([#99](https://github.com/sunggun-yu/envp/issues/99)) ([862ce36](https://github.com/sunggun-yu/envp/commit/862ce3666e3c853704da1f45780f63270fbc16df))

## [1.3.1](https://github.com/sunggun-yu/envp/compare/v1.3.0...v1.3.1) (2023-11-19)


### Bug Fixes

* output of init-script ([#96](https://github.com/sunggun-yu/envp/issues/96)) ([6c9b8d6](https://github.com/sunggun-yu/envp/commit/6c9b8d66a01c05a7fcd168500dfc5f1d89e36ac3))

## [1.3.0](https://github.com/sunggun-yu/envp/compare/v1.2.1...v1.3.0) (2023-11-18)


### Features

* init-script to initiate environment for profile ([#90](https://github.com/sunggun-yu/envp/issues/90)) ([65301db](https://github.com/sunggun-yu/envp/commit/65301db02d446b5993bd12e42d3cc1b860124564))

# Changelog

## [0.7.1](https://github.com/cloudnative-pg/barman-cloud/compare/v0.7.0...v0.7.1) (2026-12-26)


### Bug Fixes

* **ci:** drop stdout from check-uncommitted ([266be24](https://github.com/cloudnative-pg/barman-cloud/commit/266be2470bff74b4fdeafee5a4ec5c4511c22755))
* **deps:** update all non-major go dependencies ([887705b](https://github.com/cloudnative-pg/barman-cloud/commit/887705b6331149ac6a34c42e7c01763d69a04c7a))
* **deps:** update all non-major go dependencies ([#354](https://github.com/cloudnative-pg/barman-cloud/issues/354)) ([47454b9](https://github.com/cloudnative-pg/barman-cloud/commit/47454b9267bb79644d71615ef58e7d4a850948eb))
* **deps:** update all non-major go dependencies ([#365](https://github.com/cloudnative-pg/barman-cloud/issues/365)) ([abe38c8](https://github.com/cloudnative-pg/barman-cloud/commit/abe38c85425b5dfefece24f4e918255d03fc2742))
* **deps:** update all non-major go dependencies ([#370](https://github.com/cloudnative-pg/barman-cloud/issues/370)) ([57d9aa8](https://github.com/cloudnative-pg/barman-cloud/commit/57d9aa85da230e1be54c59c9b4bd27bff62069ce))
* **deps:** update all non-major go dependencies ([#372](https://github.com/cloudnative-pg/barman-cloud/issues/372)) ([0eea24e](https://github.com/cloudnative-pg/barman-cloud/commit/0eea24ea1b70df5a83595d8d1449ae6e59c0bc09))
* **deps:** update all non-major go dependencies ([#373](https://github.com/cloudnative-pg/barman-cloud/issues/373)) ([19d566b](https://github.com/cloudnative-pg/barman-cloud/commit/19d566bd56f77f43660ccefee2501b7d49a5c2ca))
* **deps:** update all non-major go dependencies ([#374](https://github.com/cloudnative-pg/barman-cloud/issues/374)) ([96f9a13](https://github.com/cloudnative-pg/barman-cloud/commit/96f9a1358bbacec016b9c874ed2ab19380870c2e))
* **deps:** update k8s.io/utils digest to 0fdc4ec ([#358](https://github.com/cloudnative-pg/barman-cloud/issues/358)) ([d375385](https://github.com/cloudnative-pg/barman-cloud/commit/d375385921e2453e55acecf4563f6d4bbf3580a3))
* **deps:** update k8s.io/utils digest to 229abab ([1d70afd](https://github.com/cloudnative-pg/barman-cloud/commit/1d70afd18a700a4f01455470c2d580dd98e9e601))
* **deps:** update k8s.io/utils digest to ca04ba5 ([8be52e5](https://github.com/cloudnative-pg/barman-cloud/commit/8be52e51dd7c2c80e33a741df9df792affb82912))
* **deps:** update kubernetes monorepo to v0.37.2 ([c248de4](https://github.com/cloudnative-pg/barman-cloud/commit/c248de4a506291c42f59f98a105cd0fe44c95427))
* **deps:** update kubernetes monorepo to v0.37.3 ([5108fc3](https://github.com/cloudnative-pg/barman-cloud/commit/5108fc3efc1ed9a114824a77fa2bae3502b584b3))
* **deps:** update kubernetes monorepo to v0.37.4 ([b05cff6](https://github.com/cloudnative-pg/barman-cloud/commit/b05cff696158cc088ccaae16afd84923625e8b0a))
* **deps:** update module github.com/cloudnative-pg/machinery to v0.7.0 ([bae31de](https://github.com/cloudnative-pg/barman-cloud/commit/bae31de577f751a4b2fc430a56ccdf556f15382a))
* **deps:** update module github.com/onsi/ginkgo/v2 to v2.34.0 ([33e1688](https://github.com/cloudnative-pg/barman-cloud/commit/33e16886d914eac83ad6342f8f246b8f1da0bb4c))
* **deps:** update module github.com/onsi/ginkgo/v2 to v2.37.0 ([#362](https://github.com/cloudnative-pg/barman-cloud/issues/362)) ([adb3005](https://github.com/cloudnative-pg/barman-cloud/commit/adb300522c1574191cfe7d613ea20c9cd1af991b))
* **deps:** update module github.com/onsi/gomega to v1.46.0 ([#367](https://github.com/cloudnative-pg/barman-cloud/issues/367)) ([bbaeda5](https://github.com/cloudnative-pg/barman-cloud/commit/bbaeda5ea09e22d7c99012bb19ec8ac467b6cb75))
* **deps:** update module golang.org/x/sys to v0.50.0 ([a4d1024](https://github.com/cloudnative-pg/barman-cloud/commit/a4d10248623244ce927ba27507a04ae98bac6200))
* **deps:** update module golang.org/x/sys to v0.51.0 ([#357](https://github.com/cloudnative-pg/barman-cloud/issues/357)) ([ea4338b](https://github.com/cloudnative-pg/barman-cloud/commit/ea4338b2b95b66aef3c931f21ecb2b869ee648b9))
* **deps:** update module sigs.k8s.io/controller-runtime to v0.25.3 ([31fd236](https://github.com/cloudnative-pg/barman-cloud/commit/31fd2364505d27812209c680330f7f63abca384e))

## [0.7.0](https://github.com/cloudnative-pg/barman-cloud/compare/v0.6.0...v0.7.0) (2026-10-20)


### Features

* **api:** add `s3AddressingStyle` for S3-compatible stores ([#288](https://github.com/cloudnative-pg/barman-cloud/issues/288)) ([603c484](https://github.com/cloudnative-pg/barman-cloud/commit/603c4849d2d92726520029894fc27296b7536e34))
* **backup:** allow zstd compression for base backups ([#310](https://github.com/cloudnative-pg/barman-cloud/issues/310)) ([406497e](https://github.com/cloudnative-pg/barman-cloud/commit/406497ed9514f273b2491f35a9eacb0fc9524054)), refs [#305](https://github.com/cloudnative-pg/barman-cloud/issues/305)
* **s3:** support SSE-C customer-provided keys ([#284](https://github.com/cloudnative-pg/barman-cloud/issues/284)) ([ddd6050](https://github.com/cloudnative-pg/barman-cloud/commit/ddd605057b737fb3ec9f32c8b64d7030a6952298))


### Bug Fixes

* **catalog:** skip failed backups ([#314](https://github.com/cloudnative-pg/barman-cloud/issues/314)) ([1b9b10f](https://github.com/cloudnative-pg/barman-cloud/commit/1b9b10fb2c8e0678bb6d6fca04f44a34a7cb4b55)), refs [#313](https://github.com/cloudnative-pg/barman-cloud/issues/313)
* **deps:** update all non-major go dependencies ([#300](https://github.com/cloudnative-pg/barman-cloud/issues/300)) ([8785d26](https://github.com/cloudnative-pg/barman-cloud/commit/8785d26f1d41eddeb4eec1ffcd74af407f2e2378))
* **deps:** update all non-major go dependencies ([#320](https://github.com/cloudnative-pg/barman-cloud/issues/320)) ([037fc67](https://github.com/cloudnative-pg/barman-cloud/commit/037fc67677fd8d43290caeaf1c8b274a68779ef5))
* **deps:** update kubernetes monorepo to v0.37.1 ([#307](https://github.com/cloudnative-pg/barman-cloud/issues/307)) ([7dc3f53](https://github.com/cloudnative-pg/barman-cloud/commit/7dc3f53954c82990cb8618b90fb3c54f35f0e34a))
* **deps:** update module sigs.k8s.io/controller-runtime to v0.25.1 ([#299](https://github.com/cloudnative-pg/barman-cloud/issues/299)) ([71f2898](https://github.com/cloudnative-pg/barman-cloud/commit/71f289838b98ad979178a87b690129f8e1c9ac63))
* **deps:** update module sigs.k8s.io/controller-runtime to v0.25.2 ([#312](https://github.com/cloudnative-pg/barman-cloud/issues/312)) ([f388bd5](https://github.com/cloudnative-pg/barman-cloud/commit/f388bd599185f7b983a83a24b97ff3f8aca72cb1))
* **gcs:** use a separate credentials file per secret key ([#309](https://github.com/cloudnative-pg/barman-cloud/issues/309)) ([6face7d](https://github.com/cloudnative-pg/barman-cloud/commit/6face7d47bf3411a87c759522dc0a7621fd1d0c9))
* require a strict majority to pass a gitvote vote ([#302](https://github.com/cloudnative-pg/barman-cloud/issues/302)) ([cb94acf](https://github.com/cloudnative-pg/barman-cloud/commit/cb94acf8ae640563a7fce4f12e6843943428f7f7))
* **restorer:** scope end-of-WAL markers by WAL timeline ([#277](https://github.com/cloudnative-pg/barman-cloud/issues/277)) ([c883212](https://github.com/cloudnative-pg/barman-cloud/commit/c88321248717167d3b3cdefcd8037667610f0ee3)), refs [#276](https://github.com/cloudnative-pg/barman-cloud/issues/276)

## [0.6.0](https://github.com/cloudnative-pg/barman-cloud/compare/v0.5.1...v0.6.0) (2026-09-02)


### Features

* **api:** support additional command args for barman-cloud-restore ([#242](https://github.com/cloudnative-pg/barman-cloud/issues/242)) ([5c21c6a](https://github.com/cloudnative-pg/barman-cloud/commit/5c21c6adaa4b7091d7e54dd61a04709b726473a0))
* **ip:** assign copyright to the Linux Foundation ([#218](https://github.com/cloudnative-pg/barman-cloud/issues/218)) ([0936320](https://github.com/cloudnative-pg/barman-cloud/commit/093632092abc8444baff225acff9d440f9c5f96b))
* **restorer:** add sentinel errors for WAL restore failures ([#253](https://github.com/cloudnative-pg/barman-cloud/issues/253)) ([bb683bf](https://github.com/cloudnative-pg/barman-cloud/commit/bb683bf8d82a5d7928aec6b269b35bd626c92766))


### Bug Fixes

* **deps:** update all non-major go dependencies ([#222](https://github.com/cloudnative-pg/barman-cloud/issues/222)) ([467fdb6](https://github.com/cloudnative-pg/barman-cloud/commit/467fdb61cecea12d6580e271445e52e8adf744cb))
* **deps:** update all non-major go dependencies ([#243](https://github.com/cloudnative-pg/barman-cloud/issues/243)) ([a90f9c2](https://github.com/cloudnative-pg/barman-cloud/commit/a90f9c2afe9b3076c6443cfc5344de800eaa81f9))
* **deps:** update all non-major go dependencies ([#265](https://github.com/cloudnative-pg/barman-cloud/issues/265)) ([9f78a86](https://github.com/cloudnative-pg/barman-cloud/commit/9f78a86ae3d8886620604c1ab44cc7e42bee86f3))
* **deps:** update all non-major go dependencies ([#271](https://github.com/cloudnative-pg/barman-cloud/issues/271)) ([f472096](https://github.com/cloudnative-pg/barman-cloud/commit/f47209630530c9de1ce1458130ebe9f3d5d53d8d))
* **deps:** update all non-major go dependencies ([#291](https://github.com/cloudnative-pg/barman-cloud/issues/291)) ([06e968a](https://github.com/cloudnative-pg/barman-cloud/commit/06e968a89a2ed8d4ed90cf4843648fa0b331709b))
* **deps:** update all non-major go dependencies to v0.46.0 ([#262](https://github.com/cloudnative-pg/barman-cloud/issues/262)) ([bd68198](https://github.com/cloudnative-pg/barman-cloud/commit/bd68198c31dc516cec590a8bbac004f4f61b76c4))
* **deps:** update k8s.io/utils digest to cf1189d ([#281](https://github.com/cloudnative-pg/barman-cloud/issues/281)) ([48400ef](https://github.com/cloudnative-pg/barman-cloud/commit/48400efa7b680f8503f18d4647c157cefc38b94b))
* **deps:** update kubernetes monorepo to v0.36.1 ([#241](https://github.com/cloudnative-pg/barman-cloud/issues/241)) ([2c03f9f](https://github.com/cloudnative-pg/barman-cloud/commit/2c03f9f9613995e7addd4da2c6a3746492d409de))
* **deps:** update kubernetes monorepo to v0.36.2 ([#264](https://github.com/cloudnative-pg/barman-cloud/issues/264)) ([19619e8](https://github.com/cloudnative-pg/barman-cloud/commit/19619e82178b9cf6e74953e36563575b763d63ea))
* **deps:** update kubernetes monorepo to v0.37.0 ([#286](https://github.com/cloudnative-pg/barman-cloud/issues/286)) ([e5fff1d](https://github.com/cloudnative-pg/barman-cloud/commit/e5fff1d0802ba92d33403c7794fd778f2d8576a3))
* **deps:** update module github.com/cloudnative-pg/machinery to v0.5.0 ([#251](https://github.com/cloudnative-pg/barman-cloud/issues/251)) ([a858228](https://github.com/cloudnative-pg/barman-cloud/commit/a858228428cc12e0f028849f63e48c6702d201c9))
* **deps:** update module github.com/cloudnative-pg/machinery to v0.6.0 ([#296](https://github.com/cloudnative-pg/barman-cloud/issues/296)) ([d7fc1ce](https://github.com/cloudnative-pg/barman-cloud/commit/d7fc1ce210be0c23b53c8c902f080b61d81a232c))
* **deps:** update module github.com/onsi/ginkgo/v2 to v2.28.2 ([#219](https://github.com/cloudnative-pg/barman-cloud/issues/219)) ([c400a2e](https://github.com/cloudnative-pg/barman-cloud/commit/c400a2ebc4edc0965824852021f70b49f69f76e0))
* **deps:** update module golang.org/x/sys to v0.44.0 ([#238](https://github.com/cloudnative-pg/barman-cloud/issues/238)) ([bac2182](https://github.com/cloudnative-pg/barman-cloud/commit/bac21829d96aca1d8dad986ad537ae7b2481ccd8))
* **deps:** update module golang.org/x/sys to v0.45.0 ([#248](https://github.com/cloudnative-pg/barman-cloud/issues/248)) ([9ca5269](https://github.com/cloudnative-pg/barman-cloud/commit/9ca52695f4b3315c6b112bd9864dc11fa5f1bdbc))
* **deps:** update module golang.org/x/sys to v0.47.0 ([#280](https://github.com/cloudnative-pg/barman-cloud/issues/280)) ([1776aa7](https://github.com/cloudnative-pg/barman-cloud/commit/1776aa74d88190bfc1bb1fdcc2d6c8ac5871295f))
* **deps:** update module sigs.k8s.io/controller-runtime to v0.24.0 ([#223](https://github.com/cloudnative-pg/barman-cloud/issues/223)) ([fd4b0e6](https://github.com/cloudnative-pg/barman-cloud/commit/fd4b0e67da914be19e52935fd06cc3e4331ac31b))
* **deps:** update module sigs.k8s.io/controller-runtime to v0.24.1 ([#240](https://github.com/cloudnative-pg/barman-cloud/issues/240)) ([7c37994](https://github.com/cloudnative-pg/barman-cloud/commit/7c379948eac3684fe4f0fc8a52dd89d9af594fd9))

## [0.5.1](https://github.com/cloudnative-pg/barman-cloud/compare/v0.5.0...v0.5.1) (2026-04-21)


### Bug Fixes

* allow lz4 compression for base backups ([#216](https://github.com/cloudnative-pg/barman-cloud/issues/216)) ([a3527b4](https://github.com/cloudnative-pg/barman-cloud/commit/a3527b40e57ccca281fe4844790bf300bf4429d9)), closes [#215](https://github.com/cloudnative-pg/barman-cloud/issues/215)
* **deps:** update all non-major go dependencies ([#211](https://github.com/cloudnative-pg/barman-cloud/issues/211)) ([5fef32a](https://github.com/cloudnative-pg/barman-cloud/commit/5fef32a9515094ac9a09ec143817977a18823cd1))
* **deps:** update kubernetes monorepo to v0.35.4 ([#206](https://github.com/cloudnative-pg/barman-cloud/issues/206)) ([ef2ec36](https://github.com/cloudnative-pg/barman-cloud/commit/ef2ec3672076b2a03688506ef7f51de2031407c5))

## [0.5.0](https://github.com/cloudnative-pg/barman-cloud/compare/v0.4.0...v0.5.0) (2026-03-12)


### Features

* Add DefaultAzureCredential authentication support ([#174](https://github.com/cloudnative-pg/barman-cloud/issues/174)) ([ced266c](https://github.com/cloudnative-pg/barman-cloud/commit/ced266c145f54624b17a0568670fc77f0722203d))


### Bug Fixes

* **azure:** require storage account for explicit credentials ([#177](https://github.com/cloudnative-pg/barman-cloud/issues/177)) ([20b7e0e](https://github.com/cloudnative-pg/barman-cloud/commit/20b7e0e10b0f6e75828e13b89f92cf7810c4d21e))
* **deps:** update all non-major go dependencies ([#182](https://github.com/cloudnative-pg/barman-cloud/issues/182)) ([157c585](https://github.com/cloudnative-pg/barman-cloud/commit/157c5851eb558df620f8ed73cb251aca83f10f2f))
* **deps:** update kubernetes packages to v0.35.2 ([#193](https://github.com/cloudnative-pg/barman-cloud/issues/193)) ([d949a07](https://github.com/cloudnative-pg/barman-cloud/commit/d949a07679adca655ee9a5775b11aeae7cd9aeff))
* **deps:** update module github.com/cloudnative-pg/machinery to v0.3.3 ([#178](https://github.com/cloudnative-pg/barman-cloud/issues/178)) ([1030369](https://github.com/cloudnative-pg/barman-cloud/commit/1030369f3b81b97116cb0e3e910562833f3180e5))
* **deps:** update module golang.org/x/sys to v0.41.0 ([#190](https://github.com/cloudnative-pg/barman-cloud/issues/190)) ([45445d4](https://github.com/cloudnative-pg/barman-cloud/commit/45445d4339f63fc40cc2eb1901f0f195e9ca86d9))
* **deps:** update module golang.org/x/sys to v0.42.0 ([#201](https://github.com/cloudnative-pg/barman-cloud/issues/201)) ([d2d6e03](https://github.com/cloudnative-pg/barman-cloud/commit/d2d6e03f4293b5e3e0c8c54d04250c52a9e209f4))
* **deps:** update module sigs.k8s.io/controller-runtime to v0.23.1 ([#187](https://github.com/cloudnative-pg/barman-cloud/issues/187)) ([15cac4a](https://github.com/cloudnative-pg/barman-cloud/commit/15cac4ac53f07dba8dab5feaff1e034dbbfbc6cb))
* **deps:** update module sigs.k8s.io/controller-runtime to v0.23.3 ([#200](https://github.com/cloudnative-pg/barman-cloud/issues/200)) ([fddea0b](https://github.com/cloudnative-pg/barman-cloud/commit/fddea0b7f46c6978733d6e3a916a5da7161d2c39))
* misleading message about Azure if no ObjectStore credentials defined ([#188](https://github.com/cloudnative-pg/barman-cloud/issues/188)) ([6e3e20f](https://github.com/cloudnative-pg/barman-cloud/commit/6e3e20fe5bb1b87fcf85b07bf134c0871a2983ec))
* use atomic writes for parallel WAL restore spool ([#198](https://github.com/cloudnative-pg/barman-cloud/issues/198)) ([e89e4ac](https://github.com/cloudnative-pg/barman-cloud/commit/e89e4ac1f22fd853923a1f90f5e7ac9adb024ad7))

## [0.4.0](https://github.com/cloudnative-pg/barman-cloud/compare/v0.3.3...v0.4.0) (2025-12-24)


### Features

* drop archived WAL files from OS page cache ([#169](https://github.com/cloudnative-pg/barman-cloud/issues/169)) ([1d476f1](https://github.com/cloudnative-pg/barman-cloud/commit/1d476f125c5b0f36402998e791cb7e6ae4fed9ae))


### Bug Fixes

* **deps:** update all non-major go dependencies ([#148](https://github.com/cloudnative-pg/barman-cloud/issues/148)) ([549ec2f](https://github.com/cloudnative-pg/barman-cloud/commit/549ec2f47526ffa0ba40d10e55f44e7b731ed9b7))
* **deps:** update all non-major go dependencies ([#171](https://github.com/cloudnative-pg/barman-cloud/issues/171)) ([1d0e97b](https://github.com/cloudnative-pg/barman-cloud/commit/1d0e97bf6f72c8c351a4fed3a3df878655d5c43e))
* **deps:** update module github.com/onsi/ginkgo/v2 to v2.27.2 ([#165](https://github.com/cloudnative-pg/barman-cloud/issues/165)) ([35b3c9b](https://github.com/cloudnative-pg/barman-cloud/commit/35b3c9b9549a49a3527cbb2ad72fd1f20466589b))
* **deps:** update module k8s.io/api to v0.35.0 ([#147](https://github.com/cloudnative-pg/barman-cloud/issues/147)) ([cf14db6](https://github.com/cloudnative-pg/barman-cloud/commit/cf14db656f0dfa9911a6bc66910e4a5daa9d8eff))

## [0.3.3](https://github.com/cloudnative-pg/barman-cloud/compare/v0.3.2...v0.3.3) (2025-08-11)


### Bug Fixes

* **deps:** update module github.com/cloudnative-pg/machinery to v0.3.1 ([#142](https://github.com/cloudnative-pg/barman-cloud/issues/142)) ([276b8dd](https://github.com/cloudnative-pg/barman-cloud/commit/276b8dd9cb9c99062bba20399ccaf996e16e4c86))

## [0.3.2](https://github.com/cloudnative-pg/barman-cloud/compare/v0.3.1...v0.3.2) (2025-08-11)


### Bug Fixes

* **deps:** update all non-major go dependencies ([#109](https://github.com/cloudnative-pg/barman-cloud/issues/109)) ([6bb2b14](https://github.com/cloudnative-pg/barman-cloud/commit/6bb2b14d3e54d9d9ec27377430f93f7c7077d34e))
* **deps:** update all non-major go dependencies ([#136](https://github.com/cloudnative-pg/barman-cloud/issues/136)) ([ee0a802](https://github.com/cloudnative-pg/barman-cloud/commit/ee0a802628a1bdc9232837fa5853b0c14700b6fb))
* **deps:** update kubernetes packages to v0.33.1 ([#117](https://github.com/cloudnative-pg/barman-cloud/issues/117)) ([da740ad](https://github.com/cloudnative-pg/barman-cloud/commit/da740adb71f97e65c9471276c20bcf5b3972eeba))
* **deps:** update kubernetes packages to v0.33.3 ([#132](https://github.com/cloudnative-pg/barman-cloud/issues/132)) ([bcd06b7](https://github.com/cloudnative-pg/barman-cloud/commit/bcd06b750a126850852b4d3a636da0de5e1af1b0))
* **deps:** update module sigs.k8s.io/controller-runtime to v0.21.0 ([#125](https://github.com/cloudnative-pg/barman-cloud/issues/125)) ([96af481](https://github.com/cloudnative-pg/barman-cloud/commit/96af4817196af0b7df154bbb2e480f9571c3ffb1))

## [0.3.1](https://github.com/cloudnative-pg/barman-cloud/compare/v0.3.0...v0.3.1) (2025-03-27)


### Bug Fixes

* **deps:** update all non-major go dependencies ([#92](https://github.com/cloudnative-pg/barman-cloud/issues/92)) ([1e425f4](https://github.com/cloudnative-pg/barman-cloud/commit/1e425f4272b7b36b41c94ea89bbbb863ee7ed864))
* **deps:** update kubernetes packages to v0.32.3 ([#80](https://github.com/cloudnative-pg/barman-cloud/issues/80)) ([aed9756](https://github.com/cloudnative-pg/barman-cloud/commit/aed9756f643f314fb7c6f6fd074dc7b44fd95872))
* **deps:** update module github.com/cloudnative-pg/machinery to v0.2.0 ([#101](https://github.com/cloudnative-pg/barman-cloud/issues/101)) ([a40877d](https://github.com/cloudnative-pg/barman-cloud/commit/a40877d28dcdd403f0657640693df5bde3e98c4b))
* **deps:** update module github.com/onsi/ginkgo/v2 to v2.23.1 ([#91](https://github.com/cloudnative-pg/barman-cloud/issues/91)) ([42588ca](https://github.com/cloudnative-pg/barman-cloud/commit/42588ca339ce6ce178f4ec1a1a301acb933785e2))
* **deps:** update module sigs.k8s.io/controller-runtime to v0.20.4 ([#77](https://github.com/cloudnative-pg/barman-cloud/issues/77)) ([981604e](https://github.com/cloudnative-pg/barman-cloud/commit/981604e2d24940f84f6f88088c920ce3e37eb172))
* remove lz4, xz, and zstd compression for backups ([#89](https://github.com/cloudnative-pg/barman-cloud/issues/89)) ([d53d05b](https://github.com/cloudnative-pg/barman-cloud/commit/d53d05b8f023dab6be20bd9bbb0b592470ef8662)), closes [#88](https://github.com/cloudnative-pg/barman-cloud/issues/88)
* use a fixed golangci-lint version ([#94](https://github.com/cloudnative-pg/barman-cloud/issues/94)) ([b1df782](https://github.com/cloudnative-pg/barman-cloud/commit/b1df7824d821742a26cd03651ed2ab6a1426e397))

## [0.3.0](https://github.com/cloudnative-pg/barman-cloud/compare/v0.2.0...v0.3.0) (2025-03-18)


### Features

* add lz4, xz, and zstd compression ([#82](https://github.com/cloudnative-pg/barman-cloud/issues/82)) ([6848fd4](https://github.com/cloudnative-pg/barman-cloud/commit/6848fd45696b2eb66ea2b40b4c3a006e64028bcc))

## [0.2.0](https://github.com/cloudnative-pg/barman-cloud/compare/v0.1.0...v0.2.0) (2025-03-13)


### Features

* allow using a custom directory for CA certificates ([#78](https://github.com/cloudnative-pg/barman-cloud/issues/78)) ([3fc2d78](https://github.com/cloudnative-pg/barman-cloud/commit/3fc2d78dca9ab469f7460f1faaa975b802baab95))


### Bug Fixes

* **deps:** update module github.com/onsi/ginkgo/v2 to v2.23.0 ([#76](https://github.com/cloudnative-pg/barman-cloud/issues/76)) ([72ba30c](https://github.com/cloudnative-pg/barman-cloud/commit/72ba30c8e72d8c71aeae594f72ccd5ce6b2b6421))

## 0.1.0 (2025-02-26)


### Features

* ability to defaultAzureCredential for azure-blob-storage  ([#64](https://github.com/cloudnative-pg/barman-cloud/issues/64)) ([1a6b98d](https://github.com/cloudnative-pg/barman-cloud/commit/1a6b98ded711a39c01042402d04b2cba7e48932d)), closes [#59](https://github.com/cloudnative-pg/barman-cloud/issues/59)
* add webhook validator `ValidateBackupConfiguration` ([#14](https://github.com/cloudnative-pg/barman-cloud/issues/14)) ([7b60289](https://github.com/cloudnative-pg/barman-cloud/commit/7b60289361469ddf5ef1167b91958cab4394e3e3))
* initial import ([#2](https://github.com/cloudnative-pg/barman-cloud/issues/2)) ([44955af](https://github.com/cloudnative-pg/barman-cloud/commit/44955af09635c3dc0fffaa005d5a6274540bf405))
* make barman catalog compatible with the common backup interface ([#16](https://github.com/cloudnative-pg/barman-cloud/issues/16)) ([7b615ee](https://github.com/cloudnative-pg/barman-cloud/commit/7b615eefebac00b2b2b6d6edf7631485d7c6c8d3))
* support ISO format for dates in the barman-cloud output ([#49](https://github.com/cloudnative-pg/barman-cloud/issues/49)) ([d99f49b](https://github.com/cloudnative-pg/barman-cloud/commit/d99f49ba79d7059fa16ad54ff34fdda5d2286ced))


### Bug Fixes

* **deps:** update all non-major go dependencies ([#41](https://github.com/cloudnative-pg/barman-cloud/issues/41)) ([ae6c240](https://github.com/cloudnative-pg/barman-cloud/commit/ae6c2408bd14ebdc8443322988f3a5ab7e9e4730))
* **deps:** update all non-major go dependencies ([#43](https://github.com/cloudnative-pg/barman-cloud/issues/43)) ([10ef19b](https://github.com/cloudnative-pg/barman-cloud/commit/10ef19b66efec518beaf55977dece9680b45f95d))
* **deps:** update github.com/cloudnative-pg/machinery digest to 01cb70a ([#15](https://github.com/cloudnative-pg/barman-cloud/issues/15)) ([4e3e45c](https://github.com/cloudnative-pg/barman-cloud/commit/4e3e45cb0a5b1504c6efc9c2d7c3322b11ff35ba))
* **deps:** update github.com/cloudnative-pg/machinery digest to 6c50ae1 ([#10](https://github.com/cloudnative-pg/barman-cloud/issues/10)) ([70ddc94](https://github.com/cloudnative-pg/barman-cloud/commit/70ddc94656cce689c0766a2225d73aff388f1b53))
* **deps:** update github.com/cloudnative-pg/machinery digest to 9dd62b9 ([#21](https://github.com/cloudnative-pg/barman-cloud/issues/21)) ([bca019e](https://github.com/cloudnative-pg/barman-cloud/commit/bca019ea378221a45d587617063fe05cecd37ca5))
* **deps:** update github.com/cloudnative-pg/machinery digest to c27747f ([#27](https://github.com/cloudnative-pg/barman-cloud/issues/27)) ([71ee406](https://github.com/cloudnative-pg/barman-cloud/commit/71ee4065f9c76904490a31b28b8f598982f10e39))
* **deps:** update kubernetes packages to v0.32.2 ([#12](https://github.com/cloudnative-pg/barman-cloud/issues/12)) ([cfcb8af](https://github.com/cloudnative-pg/barman-cloud/commit/cfcb8af064e78f7b21ac11a3be6d7871a9610d0e))
* **deps:** update module github.com/cloudnative-pg/machinery to v0.1.0 ([#70](https://github.com/cloudnative-pg/barman-cloud/issues/70)) ([cb9c4f4](https://github.com/cloudnative-pg/barman-cloud/commit/cb9c4f4985476e4658fa5c814cfdc28ef276acb3))
* **deps:** update module sigs.k8s.io/controller-runtime to v0.20.2 ([#13](https://github.com/cloudnative-pg/barman-cloud/issues/13)) ([10d088c](https://github.com/cloudnative-pg/barman-cloud/commit/10d088c910ea5da92a39b1021790239b8890dad2))
* notify in the logs about backup completion ([#34](https://github.com/cloudnative-pg/barman-cloud/issues/34)) ([44f56f7](https://github.com/cloudnative-pg/barman-cloud/commit/44f56f711a5caa4f03ee5a971c0c7c75267ae632))
* **PITR:** compare TargetLSN with backup EndLSN instead of BeginLSN ([#56](https://github.com/cloudnative-pg/barman-cloud/issues/56)) ([018944b](https://github.com/cloudnative-pg/barman-cloud/commit/018944b15fd48aa8ae7dffa86829d49d1788ad9f)), closes [#6536](https://github.com/cloudnative-pg/barman-cloud/issues/6536)
* use RFC3339 format to parse ISO times ([#55](https://github.com/cloudnative-pg/barman-cloud/issues/55)) ([134c7de](https://github.com/cloudnative-pg/barman-cloud/commit/134c7de4954a53407d9da8ac3018ca689144bc41))

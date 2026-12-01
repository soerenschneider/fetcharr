# Changelog

## [1.5.0](https://github.com/soerenschneider/fetcharr/compare/v1.4.0...v1.5.0) (2026-12-01)


### Features

* add jsonl sync history ([12812a7](https://github.com/soerenschneider/fetcharr/commit/12812a7924901e8841636ac4800c4b887323af2d))
* **api:** add openapi spec, generated client and history endpoint ([054030e](https://github.com/soerenschneider/fetcharr/commit/054030e55a2e28a2e5bbd5b3d515f6df2736f6ed))
* **api:** move the api out of the webhook_server event source ([5fe08f1](https://github.com/soerenschneider/fetcharr/commit/5fe08f120b1ddb19797950c2e2b1ebbda905b27c))
* **webhook:** add healthz endpoint ([a399fcd](https://github.com/soerenschneider/fetcharr/commit/a399fcd5d45bd1beeb866ec4ac1797b05f262731))


### Bug Fixes

* **config:** add missing imports ([7e8ba1e](https://github.com/soerenschneider/fetcharr/commit/7e8ba1ec5d8b92ab8eeac1f40cd6d6b2fe331079))
* **deps:** bump go.yaml.in dependency ([d22f3ee](https://github.com/soerenschneider/fetcharr/commit/d22f3eefa43d001cf10aeeb8b0dcbc457d9900d7))
* **history:** prepend newline when writing data if history does not end with newline ([c731d3e](https://github.com/soerenschneider/fetcharr/commit/c731d3ee16a5a8b6465b2bed79d137776b995b00))
* use correct prometheus metrics type ([5327beb](https://github.com/soerenschneider/fetcharr/commit/5327beb5c135b76c0003577c8ad51f81cfc23861))
* **webhook:** only trust forwarding headers from trusted proxies ([90e6ed8](https://github.com/soerenschneider/fetcharr/commit/90e6ed8c3101d4f6b690f9aaa2fe3cd1bae7efb4))

## [1.4.0](https://github.com/soerenschneider/fetcharr/compare/v1.3.0...v1.4.0) (2026-11-28)


### Features

* add gotify and jellyfin hooks ([f14127d](https://github.com/soerenschneider/fetcharr/commit/f14127d7a54137cd84d87ea4468d87bbebc681ef))
* make cooldown timer configurable ([a214bce](https://github.com/soerenschneider/fetcharr/commit/a214bce6e345482947f4c809b915b51dcc8c66f2))


### Bug Fixes

* accept webhook hooks without encoded_data_file ([b3d0581](https://github.com/soerenschneider/fetcharr/commit/b3d0581fa3a38178c6b21eadbeb4cdf8050e79cd))
* allow configs without ticker ([559ae75](https://github.com/soerenschneider/fetcharr/commit/559ae757627dea5ee801bfbbd9e42ce463e0b4c5))
* allow kafka partition without consumer group ([8cea32a](https://github.com/soerenschneider/fetcharr/commit/8cea32ac4c330a7cac1ca3024bbb2b19290ce02b))
* avoid panic when a cmd hook without args fails ([3a4730b](https://github.com/soerenschneider/fetcharr/commit/3a4730b350ec70eb855be2ef00617b8ce468fd83))
* count rabbitmq errors by code ([783ebaa](https://github.com/soerenschneider/fetcharr/commit/783ebaa63402ff7c7dce91cb4cc57c63b42d5369))
* **deps:** bump all deps ([e9c3417](https://github.com/soerenschneider/fetcharr/commit/e9c341779f11df96ee285745e89b9bea54af7671))
* don't quote rsync exclude and rsh args ([558ea3f](https://github.com/soerenschneider/fetcharr/commit/558ea3fb8acac3e960733147dacb6b4eae9fc299))
* don't trigger kafka sync on read errors or shutdown ([5cf2050](https://github.com/soerenschneider/fetcharr/commit/5cf2050e02b48be865fa4e5d82c79d67094ad18c))
* execute custom gotify template file ([885096c](https://github.com/soerenschneider/fetcharr/commit/885096c1a506b025e25d6e977d415e2fbf79ba58))
* install ssh client in container image ([55d8950](https://github.com/soerenschneider/fetcharr/commit/55d8950a39362eb532231fd94a863d68422fc221))
* keep case of synced file names and skip directories ([67593ce](https://github.com/soerenschneider/fetcharr/commit/67593ce60a451d0a9a8ab147584db4196744c590))
* keep retrying rabbitmq connection ([ce916ed](https://github.com/soerenschneider/fetcharr/commit/ce916ed5f5403fb977ee2b06dee33cad27cd7115))
* make kafka tls optional ([cdd51e3](https://github.com/soerenschneider/fetcharr/commit/cdd51e3567d8b157c2ee511361fcfb98d80d577f))
* queue sync instead of dropping events during cooldown ([2b4ef27](https://github.com/soerenschneider/fetcharr/commit/2b4ef277540294d19091b68f540788a68557f376))
* read hook tokens from token_file correctly ([85e8caa](https://github.com/soerenschneider/fetcharr/commit/85e8caa1a9b73e148c67bf3568a94006004248cd))
* reconnect when rabbitmq delivery channel closes ([085555c](https://github.com/soerenschneider/fetcharr/commit/085555c4426fad04abb198f04be156941d5a3a9b))
* remove duplicated call to start app ([dcd7f50](https://github.com/soerenschneider/fetcharr/commit/dcd7f5017b815c0478dbe5c07e06fb9a34a80ba6))
* report rsync exit status and tolerate vanished files ([f62aa4e](https://github.com/soerenschneider/fetcharr/commit/f62aa4e3e96e216672f40a850d904a46f97a3ab7))
* require stage for all hook types ([5a4a9cd](https://github.com/soerenschneider/fetcharr/commit/5a4a9cdfe1a2846836ed08f3933d406633ae5765))
* send gotify token as header ([6fbaeed](https://github.com/soerenschneider/fetcharr/commit/6fbaeed81a0acefb7cb8390fac29f62a4eaad484))
* support rabbitmq client certificate auth ([5ffb94e](https://github.com/soerenschneider/fetcharr/commit/5ffb94e891e9b9d1ff4e99cc01b0f5d7632c7a22))
* validate required options of enabled event sources ([c7c91bd](https://github.com/soerenschneider/fetcharr/commit/c7c91bdc1215257d3f92d3e3a3f715a1625109f3))

## [1.3.0](https://github.com/soerenschneider/fetcharr/compare/v1.2.0...v1.3.0) (2025-07-07)


### Features

* improve events subsystem ([b40fe43](https://github.com/soerenschneider/fetcharr/commit/b40fe43235d8e383949e289a35acdd9d0beb690f))


### Bug Fixes

* **deps:** bump github.com/go-playground/validator/v10 ([524ed5b](https://github.com/soerenschneider/fetcharr/commit/524ed5b0242c9dccf665d638e9d583481f113bb4))
* **deps:** bump github.com/go-playground/validator/v10 from 10.22.1 to 10.27.0 ([52d7a0b](https://github.com/soerenschneider/fetcharr/commit/52d7a0b9daa7e196ff4491edff230dabbbf38d2f))
* **deps:** bump github.com/hashicorp/go-retryablehttp ([ea375f3](https://github.com/soerenschneider/fetcharr/commit/ea375f3e44c062f826c0e8741dbc7ab42ef9b7dc))
* **deps:** bump github.com/hashicorp/go-retryablehttp from 0.7.7 to 0.7.8 ([af97cb4](https://github.com/soerenschneider/fetcharr/commit/af97cb4ec7fe98cbb9c34c13b77f58ef05bd3bb9))
* **deps:** bump github.com/prometheus/client_golang ([2bcbddd](https://github.com/soerenschneider/fetcharr/commit/2bcbddd7e49863aa802b9f075de347ba331544bb))
* **deps:** bump github.com/prometheus/client_golang from 1.20.3 to 1.22.0 ([6078e75](https://github.com/soerenschneider/fetcharr/commit/6078e753febf2d94fe47265e39b5bf14235b8578))
* **deps:** bump github.com/rs/zerolog from 1.33.0 to 1.34.0 ([5c0a465](https://github.com/soerenschneider/fetcharr/commit/5c0a465140b948777025704896434f88e306ace3))
* **deps:** bump github.com/rs/zerolog from 1.33.0 to 1.34.0 ([eb7d177](https://github.com/soerenschneider/fetcharr/commit/eb7d1779f705ebb772f961f1e43c4dd834b306ea))
* **deps:** bump github.com/segmentio/kafka-go from 0.4.47 to 0.4.48 ([364d385](https://github.com/soerenschneider/fetcharr/commit/364d3858cdbf62eac03deb2bbe9d25ccb5c50c45))
* **deps:** bump github.com/segmentio/kafka-go from 0.4.47 to 0.4.48 ([75040e1](https://github.com/soerenschneider/fetcharr/commit/75040e14b100ecf816c09b0d6753fd4a66edbe95))
* **deps:** bump golang.org/x/crypto from 0.24.0 to 0.35.0 ([885c2bf](https://github.com/soerenschneider/fetcharr/commit/885c2bfffb8fc858963f3bfe864fcb89fcb24230))
* **deps:** bump golang.org/x/crypto from 0.24.0 to 0.35.0 ([e9cb434](https://github.com/soerenschneider/fetcharr/commit/e9cb43433f7673e5b266ed92e86cbeb5d513071c))
* **deps:** bump golang.org/x/net from 0.26.0 to 0.38.0 ([aaf0d69](https://github.com/soerenschneider/fetcharr/commit/aaf0d693d8a91fa0b28b4688b35550eb456d57d0))
* **deps:** bump golang.org/x/net from 0.26.0 to 0.38.0 ([7a388eb](https://github.com/soerenschneider/fetcharr/commit/7a388eb0f6ad32f69807d2b4365b92dd9b9198c6))
* **deps:** Update module github.com/cenkalti/backoff/v4 to v5 ([5fb7f29](https://github.com/soerenschneider/fetcharr/commit/5fb7f29fc776c860bb999fae246ce3646ad78c78))
* **deps:** Update module github.com/cenkalti/backoff/v4 to v5 ([200d546](https://github.com/soerenschneider/fetcharr/commit/200d546cf9b7cf9e8d8546c39d64f6bb304145f8))

## [1.2.0](https://github.com/soerenschneider/fetcharr/compare/v1.1.0...v1.2.0) (2024-09-18)


### Features

* add option to exit on pre-hook error ([0aa2454](https://github.com/soerenschneider/fetcharr/commit/0aa24542eb3a73d8af5c1d8059075495131e7f81))


### Bug Fixes

* **deps:** bump alpine from 3.19.1 to 3.20.0 ([2b1cccc](https://github.com/soerenschneider/fetcharr/commit/2b1cccc65115138511f4338144754911a41355c5))
* **deps:** bump alpine from 3.20.0 to 3.20.3 ([9b93439](https://github.com/soerenschneider/fetcharr/commit/9b93439868227652d83e1510e73e4633d81c6fa6))
* **deps:** bump github.com/go-playground/validator/v10 ([fc06169](https://github.com/soerenschneider/fetcharr/commit/fc061697a54d7518e7b181e7623788451a60ff80))
* **deps:** bump github.com/hashicorp/go-retryablehttp ([cca13ca](https://github.com/soerenschneider/fetcharr/commit/cca13ca18d6b74a0f8d5ad830d0238192921fa0b))
* **deps:** bump github.com/prometheus/client_golang ([a6cca38](https://github.com/soerenschneider/fetcharr/commit/a6cca387175d93652728811d7592793bba7cba66))
* **deps:** bump github.com/rabbitmq/amqp091-go from 1.9.0 to 1.10.0 ([7c31753](https://github.com/soerenschneider/fetcharr/commit/7c31753935a97e0a3fc4554516d88ea5fe142df5))
* **deps:** bump github.com/rs/zerolog from 1.32.0 to 1.33.0 ([f7cd0c0](https://github.com/soerenschneider/fetcharr/commit/f7cd0c0431af57bf9175de9a8cbbad026469e765))
* **deps:** bump golang from 1.22.2 to 1.22.3 ([522303b](https://github.com/soerenschneider/fetcharr/commit/522303becbde097a564e525a7a42c59aff4bd718))
* **deps:** bump golang from 1.22.3 to 1.22.4 ([fd6a662](https://github.com/soerenschneider/fetcharr/commit/fd6a6628cab33c3dd49fa0708482a419015f3fef))
* **deps:** bump golang from 1.22.4 to 1.23.1 ([9c67430](https://github.com/soerenschneider/fetcharr/commit/9c6743007dca241a8b6de7fa6d39ad2ed8dde63e))

## [1.1.0](https://github.com/soerenschneider/fetcharr/compare/v1.0.0...v1.1.0) (2024-04-30)


### Features

* add rabbitmq support ([b1ac909](https://github.com/soerenschneider/fetcharr/commit/b1ac9098fac02506e8a7f8ac63dd7a97cce9e01d))


### Bug Fixes

* **deps:** Bump alpine from 3.18.5 to 3.19.1 ([40e126e](https://github.com/soerenschneider/fetcharr/commit/40e126ee7f3dfcda47f93756919aea74618c10af))
* **deps:** bump github.com/go-playground/validator/v10 ([53d2777](https://github.com/soerenschneider/fetcharr/commit/53d27773dd705c0b09b67c6a868d23fb0d65b29c))
* **deps:** bump github.com/prometheus/client_golang ([64fd65d](https://github.com/soerenschneider/fetcharr/commit/64fd65ddfc0b590fef51f08e3deb519f727428be))
* **deps:** Bump github.com/rs/zerolog from 1.31.0 to 1.32.0 ([8a4fd78](https://github.com/soerenschneider/fetcharr/commit/8a4fd78e31f2dc9653fbb2d9a3b15db88bacae1d))
* **deps:** Bump github.com/segmentio/kafka-go from 0.4.46 to 0.4.47 ([45a6c4e](https://github.com/soerenschneider/fetcharr/commit/45a6c4edf543ff50a7c9f6f837424c73ea062b79))
* **deps:** Bump golang from 1.21.4 to 1.22.0 ([0da1a65](https://github.com/soerenschneider/fetcharr/commit/0da1a65c1ec063194478cf6f03646b6544efe766))
* **deps:** bump golang from 1.22.0 to 1.22.2 ([0f57b1d](https://github.com/soerenschneider/fetcharr/commit/0f57b1d25eeb7ec994c102f176ad88e63a3935f1))
* **deps:** Bump golang.org/x/crypto from 0.14.0 to 0.17.0 ([10164e9](https://github.com/soerenschneider/fetcharr/commit/10164e97b955fcc7c9722d7c736c06cc93734801))
* **deps:** bump golang.org/x/net from 0.17.0 to 0.23.0 ([3485019](https://github.com/soerenschneider/fetcharr/commit/34850192dcc55b198c195a4a526dd911627cca97))
* **deps:** bump google.golang.org/protobuf from 1.31.0 to 1.33.0 ([4abffd3](https://github.com/soerenschneider/fetcharr/commit/4abffd3e20e4a57f7822356955145b6e07afde58))

## 1.0.0 (2023-12-04)


### Features

* Init ([b0ee650](https://github.com/soerenschneider/fetcharr/commit/b0ee65047e18fa6310f0217bd6950bf79c26067e))

## [1.4.0](https://github.com/soerenschneider/fetcharr/compare/v1.3.1...v1.4.0) (2023-12-04)


### Features

* parse filenames of transferred files ([fcc373a](https://github.com/soerenschneider/fetcharr/commit/fcc373aa669cf6d6c8c1cecdc0a15d34ab7bdb8e))


### Bug Fixes

* **deps:** bump alpine from 3.18.4 to 3.18.5 ([1d74fbf](https://github.com/soerenschneider/fetcharr/commit/1d74fbfa6adf7a917048e5ac7e9ba271baba8666))
* **deps:** bump github.com/hashicorp/go-retryablehttp ([955c696](https://github.com/soerenschneider/fetcharr/commit/955c696ce9f78fdeef27a088d8f96d323953535e))
* **deps:** bump github.com/segmentio/kafka-go from 0.4.44 to 0.4.45 ([ec734f3](https://github.com/soerenschneider/fetcharr/commit/ec734f379b5bc01cfa1608b32fd6fec134ec0ab3))
* **deps:** bump github.com/segmentio/kafka-go from 0.4.45 to 0.4.46 ([969ed6c](https://github.com/soerenschneider/fetcharr/commit/969ed6c28898cbfb81e1dd5d319b3d12894c06ec))
* **deps:** bump golang from 1.21.3 to 1.21.4 ([53c1a50](https://github.com/soerenschneider/fetcharr/commit/53c1a500ae6fc2495aba19ceaf8f74411dfae639))

## [1.3.1](https://github.com/soerenschneider/fetcharr/compare/v1.3.0...v1.3.1) (2023-11-07)


### Bug Fixes

* **deps:** bump github.com/go-playground/validator/v10 ([57a7330](https://github.com/soerenschneider/fetcharr/commit/57a73305981c72131efe26e7c93a7bb56cc192aa))
* **deps:** bump github.com/segmentio/kafka-go from 0.4.43 to 0.4.44 ([772de24](https://github.com/soerenschneider/fetcharr/commit/772de24bc333d818eafbe7d801f22dcdabf71796))
* **deps:** bump golang from 1.21.2 to 1.21.3 ([3377060](https://github.com/soerenschneider/fetcharr/commit/337706014cd140be8c40f12579ce63c20885b086))

## [1.3.0](https://github.com/soerenschneider/fetcharr/compare/v1.2.0...v1.3.0) (2023-10-13)


### Features

* add nicely formatted filesizes to struct ([73bedee](https://github.com/soerenschneider/fetcharr/commit/73bedee95d6d6d6d0c4e4e52eb4020c3ce34c40f))
* use templates to use in webhook's payload ([6df82cd](https://github.com/soerenschneider/fetcharr/commit/6df82cd12a91f905d36cfe8f98218c901c4082bc))


### Bug Fixes

* check err before trying to close body ([20066ff](https://github.com/soerenschneider/fetcharr/commit/20066ffaa2ecc0642312175cc86a075e97d1ec7b))
* fix duplicate yaml tag ([5bec101](https://github.com/soerenschneider/fetcharr/commit/5bec101fe519bb51953886e55c3ced072a541f34))
* fix printing version information ([5c9bd15](https://github.com/soerenschneider/fetcharr/commit/5c9bd15a718996eeaefc13482f606c5693ba22b4))
* return encoded data even if there's no (valid) stats object ([6edf7a3](https://github.com/soerenschneider/fetcharr/commit/6edf7a30effc1a6715a449eb7638298a0dabd571))

## [1.2.0](https://github.com/soerenschneider/fetcharr/compare/v1.1.1...v1.2.0) (2023-10-13)


### Features

* add support for webhooks ([3cfb4ef](https://github.com/soerenschneider/fetcharr/commit/3cfb4ef2f3ba3bf9677971a7f4b7f4cc0d322587))


### Bug Fixes

* add message to fatal statement ([dce6974](https://github.com/soerenschneider/fetcharr/commit/dce6974f272b9d09381dab87b98a863f89712138))
* **deps:** bump golang from 1.21.1 to 1.21.2 ([baa20c0](https://github.com/soerenschneider/fetcharr/commit/baa20c0d114b0568cc49b7537fe6e8e8ae1f5532))
* **deps:** bump golang.org/x/net from 0.10.0 to 0.17.0 ([5a44dcd](https://github.com/soerenschneider/fetcharr/commit/5a44dcd924fe272137799e5532a9d9b5dadde01b))
* use correct subsystem prefix ([d2b191f](https://github.com/soerenschneider/fetcharr/commit/d2b191f5a67f68e6926efd92ab58a3487c81ebfc))

## [1.1.1](https://github.com/soerenschneider/fetcharr/compare/v1.1.0...v1.1.1) (2023-10-04)


### Bug Fixes

* collect correct runtime ([6239f27](https://github.com/soerenschneider/fetcharr/commit/6239f27b7a229ed5da8d5869665c2ed839c9a581))
* **deps:** bump alpine from 3.18.3 to 3.18.4 ([f7914a2](https://github.com/soerenschneider/fetcharr/commit/f7914a246cbe73f4d8a40e8216338c5967557e42))
* **deps:** bump github.com/go-playground/validator/v10 ([6ad1c3d](https://github.com/soerenschneider/fetcharr/commit/6ad1c3d902b591b47e000fff20002361d5edd673))
* **deps:** bump github.com/prometheus/client_golang ([e73bf81](https://github.com/soerenschneider/fetcharr/commit/e73bf81aed3d71ab0703d1e5f93dc3b6b1439f07))
* **deps:** bump github.com/segmentio/kafka-go from 0.4.42 to 0.4.43 ([8f69439](https://github.com/soerenschneider/fetcharr/commit/8f694393d07129045e60060d18001d1e2095a053))
* rename flag to print version ([9869f0b](https://github.com/soerenschneider/fetcharr/commit/9869f0b534386b54d32821c690cb3450aeca09c2))

## [1.1.0](https://github.com/soerenschneider/fetcharr/compare/v1.0.0...v1.1.0) (2023-09-25)


### Features

* add config option for metrics handler ([727ac2c](https://github.com/soerenschneider/fetcharr/commit/727ac2cf45f214a6474538a2703b57a36da19a09))
* add further metrics ([1746e3f](https://github.com/soerenschneider/fetcharr/commit/1746e3fb9def28b07899ae2daef8b7eabc11fc1f))
* kafka client certs support ([905b7bb](https://github.com/soerenschneider/fetcharr/commit/905b7bb3d9b0a69917e2b31a0ffa68a97c8659a0))


### Bug Fixes

* **deps:** bump github.com/rs/zerolog from 1.30.0 to 1.31.0 ([8defd76](https://github.com/soerenschneider/fetcharr/commit/8defd7692e221d09eccfbc1c6f7fce1101ed3aa0))
* fix parsing stats for linux ([ae9a8ae](https://github.com/soerenschneider/fetcharr/commit/ae9a8ae54ba42b524c49af7ecb5314f5954c7a2c))

## 1.0.0 (2023-09-22)


### Miscellaneous Chores

* release 1.0.0 ([8e55f50](https://github.com/soerenschneider/fetcharr/commit/8e55f50064fb6e19743e66a9c28cb690301838de))

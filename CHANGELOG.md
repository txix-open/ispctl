### v3.4.0
* Добавлена команда `config audit` — отчёт по legacy: SECRET-переменные, referenced в UI-экспонируемых полях активных конфигураций (тег `x-ui-exposed` в схеме); код выхода `1` при нарушениях
### v3.3.1
* увеличены таймауты обращения к `isp-config-service`
### v3.3.0
* Добавлены команды `vars get`, `vars list`, `vars set`, `vars delete`, `vars upload`
* Обновлены зависимости
* Обновлена версия Go до `1.24`
### v3.2.1
* обновлены зависимости
### v3.2.0
* добавлена поддержка тегов для `gitget`
### v3.1.1
* добавлена совместимость isp-config-service 3.x.x
### v2.2.3
* updated dependencies
### v2.2.2
* updated isp-lib
### v2.2.1
* updated isp-lib
* updated isp-event-lib
## v2.2.0
* fix json output
* migrate to go mod
* update libs
## v2.1.2
* fix output '\u0026' instead '&'
## v2.1.0
* add output format for `status`
## v2.0.1
* print module version in `status` command
## v2.0.0
* add integration with isp-config-service 2.0
## v1.2.4
* migrate invoke to config service
## v1.2.3
* read configuration from `stdin` till `EOF`
## v1.2.2
* fix stack overflow
## v1.2.1
* fix bash complete with flag
* fix schema display to html
## v1.2.0
* add new command `schema`
* add bash complete
## v1.1.0
* fix status response
* add checking schema to set configuration
* add unsafe flag
* update readme
## v1.0.1
* fix spaces in strings

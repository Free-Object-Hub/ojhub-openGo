# ojhub-openGo

ojhub-opengo - open implementation of Object Hub backend in Go, which has already replaced the nodejs backend and runs in production.

# Who are we anyway?
Object hub - a platform for the Object Show Community, with emphasis on its own wiki engine and media. We deliberately abandoned popular web standards in favor of site performance - in theory the Object hub client interface runs at a stable 60 fps even on weak Chromebooks (because the entire engine was written on an Athlon 64 X2)!

# Why openGo
nodejs 150 megabytes RAM idle, openGo 13 megabytes idle, as they say - think about it.  
Correction from mid-September - openGo became Standalone, but its idle is still 25 megabytes

# Run openGo on your device

## Supported platforms
- FreeBSD - Tier 1 (primary platform)
- Android (via Termux) - Tier 1 (primary platform)
- Any Linux-based OS
- Windows (experimental and untested)

## Requirements
- Go 1.27+
- MariaDB (optional, SQLite is used by default)
- Object Hub Web Client (required to use the server)

## Let's go!
```sh
git clone https://github.com/Free-Object-Hub/ojhub-cli.git
git clone https://github.com/Free-Object-Hub/ojhub-openGo.git

cd ojhub-openGo

vi run.sh # Update the VERS_DIR variable
          # You can simply set it to "../ojhub-cli"

sh run.sh
```
If you're using SQLite, openGo will automatically initialize the database on startup. No additional database setup is required  
  
After startup, check `http://localhost/loader`, if you can see "OJHUB LOADER 1.40" - openGo is working  

# A bit of reference information
openGo was made in 8 days based on a miraculously found prototype on an almost dead HDD.  
In these 8 days I vibe-coded 50% of Object hub API and rolled it out to production.  
Since the php/node backends of this site run on FreeBSD we deliberately abandoned excessive infrastructure for the purpose of total portability of this backend implementation.

## Why Russian language?
The Object hub engine was historically created back when I (MIOBOMB) was 15 years old and I barely understood English, the reasons why comments in code and documentation are still written in Russian:
- Historical layer (everything is already in Russian everywhere)  
- I'm still not strong in English  
- Maintaining a relatively unified style everywhere  

## Long-term goal:
- Absolute portability
- 100% compatibility with legacy-php
- 100% compatibility with supported versions of object hub
- Normal and documented infrastructure
- Create federated protocol with standalone nodes and centralized head-node with all admin perms

## Federation?
YES! i'm really want to create centralized federation  
Sorry it's hard to type these things on english so i continue on russian  

### Как?
Сервера Object Hub потенциально будут делиться на 2 разных класса  
OjHub node - самостоятельный инстанс сервера связанный федеральным протоколом. Все местные изменения (например верификация проекта) являются локальными  
OjHub head node - инстанс сервера с супер-правами. Все местные изменения являются глобальными и рассылаются остальным участникам федерации  

### Почему не реплика?
Реплика противоречит нашей философии лёгкости, вместе с этим у федерации есть некоторые преимущества:  
- Полноценная децентрализация Object Hub на почти что Embedded тарифы у хостеров (256mb ram + 5gb ssd)
- Возможность со стороны сообщества поднимать собственные ноды (хоть прямо на домашнем роутере - openGo+SQLite лёгкий)
- Это тупо легче: полноценная реплика VS несколько сущностей ушедших в федеральную собственность
- И безопаснее: реплика это полная копия БД, если дать каждому право на хранение полной реплики головной базы данных, то количество утечек ваших адресов почт и IP стремительно полетит вверх

### Проблемы?
Главная проблема - openGo. Сам по себе сервер намертво пришит к локальным состояниям, и лишь создание одних только федеральных идектификаторов это уже проект на недели, если не месяцы  
Вместе с этим, на сервере придётся реализовать механизм экспорта и импорта данных, так и чтобы соответствовать GDPR, так и чтобы миграция между федеральными нодами не становилась квестом со звёздочкой  

### Что уходит в собственность федераций?
Я не уверен что тут нужен какой-то обширный скоуп, поэтому на первое время ограничусь лишь проектами, новостями, и вакансиями. Вики, комментарии, и много всякого прочего останется локальным - так в первое время почти не будет конфликтов  
Во второй итерации федераций я могу попытаться дебютировать комментарии, пользователей, их работы и возможно межсерверные уведомления, но я не уверен что эти штуки будут такими же лёгкими как первая итерация федерализации  

TODO: Everything i guess  

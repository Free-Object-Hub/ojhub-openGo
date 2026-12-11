# это моя дев среда
export SQL_DB="objecthub"
export SQL_USER="ojhub"
export SQL_PASSWD="passwd"
export SQL_HOST="localhost"
export SQL_PORT="3306"

export RAMDB_HOST="localhost"
export RAMDB_PORT="6379"
export RAMDB_PASSWD=""
export RAMDB_NUM="0"

export NODE_PORT="3000"
export RECAPTCHA="NOPE"

export TG_NEWS_RESENDER="-1003033986460"
export TG_BOT_TOKEN="bot0:LOL"
# export IMGS="/usr/local/ojhub/public/imgs/" # единственная настройка из dev среды
export IMGS="/home/miobomb/ojhub/public/imgs/"
export VERS_DIR="/home/miobomb/ojhub-cli/"

export CLI_VER="0.98.1"
export USE_TLS="0"

export ALTCHA_SECRET="NOPE"

export GOFLAGS="-buildvcs=false"

#go126 run .
/home/miobomb/go/bin/air
#./ojhub-go

# это моя дев среда
export SQL_DB="objecthub"
export SQL_USER="ojhub"
export SQL_PASSWD="passwd"
export SQL_HOST="localhost"
export SQL_PORT="3306"
export DB_DRIVER="sqlite"
export MYSQL_DSN="${SQL_USER}:${SQL_PASSWD}@tcp(${SQL_HOST}:${SQL_PORT})/${SQL_DB}?charset=utf8mb4&parseTime=true&loc=Local"
export SQLITE_PATH="ojhub.db"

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

GO="${GO:-go127}"

case "$1" in
	tools)
		shift
		if [ -z "$1" ]; then
			echo "Использование: ./run.sh tools <имя> [аргументы]"
			echo "Доступные утилиты:"
			ls tools
			exit 1
		fi
		name="$1"
		shift
		exec $GO run "./tools/$name" "$@"
		;;
	"")
		#go127 run .
		exec /home/miobomb/go/bin/air
		#./ojhub-go
		;;
	*)
		echo "Неизвестная команда: $1"
		echo "  ./run.sh                      — запуск сервера (air)"
		echo "  ./run.sh tools <имя> [арги]   — запуск утилиты из ./tools"
		exit 1
		;;
esac

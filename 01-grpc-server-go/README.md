[Все уроки](../README.md)

# Урок 01. gRPC-сервер на Go с нуля с EasyP v1

Сервис *GreeterService* принимает имя и возвращает приветствие. В этом уроке разберём, как из одного файла Protobuf получить типы Go и интерфейс сервера, вызвать метод *SayHello* и проверить совместимость контракта.

## Быстрый запуск

Понадобятся Go 1.25.5 или новее и доступ к сети для первой загрузки зависимостей. Сгенерированный код уже есть в [gen/hello/v1](gen/hello/v1/). Чтобы запустить сервер, достаточно Go.

Из корня клонированного репозитория перейдите в каталог урока.

~~~bash
cd 01-grpc-server-go
go test ./...
go run .
~~~

Не закрывайте этот терминал. В другом терминале вызовите сервер. Если утилита *grpcurl* ещё не установлена, её можно запустить через Go.

~~~bash
go run github.com/fullstorydev/grpcurl/cmd/grpcurl@v1.9.3 \
  -plaintext -d '{"name":"Маша"}' \
  127.0.0.1:50051 hello.v1.GreeterService/SayHello
~~~

Ожидаемый ответ

~~~json
{"message":"Привет, Маша!"}
~~~

Сервер слушает только loopback. В учебном примере включена рефлексия и нет TLS. Для остановки нажмите Ctrl+C в первом терминале.

## Что посмотреть в коде

- [hello.proto](proto/hello/v1/hello.proto) задаёт метод и типы сообщений.
- [protobuf.mod](protobuf.mod) задаёт корень импортов, [easyp.yaml](easyp.yaml) — правила проверок, [easyp.gen.yaml](easyp.gen.yaml) — плагины и пути генерации.
- [main.go](main.go) реализует обработчик и запускает сервер.
- [main_test.go](main_test.go) проверяет обычное имя, пробелы по краям, пустое имя и строку из пробелов.

## Повторение урока с нуля

Чтобы повторить видео с чистого листа, создайте проект *hello* за пределами клонированного репозитория. Для работы с готовым примером оставайтесь в *01-grpc-server-go* и пропустите создание проекта и копирование файлов.

### 00:51 · Подготовка

Проверьте, что команды *go version* и *git --version* доступны в терминале.

### 01:14 · Установка EasyP

Установите EasyP v1.3.1 одной командой.

~~~bash
go install github.com/easyp-tech/easyp/cmd/easyp@v1.3.1
~~~

Проверьте установку командой *easyp --version*. Ожидаемый вывод — *easyp version v1.3.1*.

В уроке установлен Go 1.25.5. Для сборки EasyP v1.3.1 нужен Go 1.26.11 или новее. С настройкой *GOTOOLCHAIN=auto* Go сам загрузил подходящую версию. Если автоматическая загрузка отключена, заранее установите подходящий Go.

Если оболочка уже находит установленные через Go утилиты, пропустите настройку путей. Иначе для стандартного каталога Go в Bash или Zsh выполните следующие команды.

~~~bash
export GOBIN="$(go env GOPATH)/bin"
export PATH="$GOBIN:$PATH"
easyp --version
~~~

Если вы уже настроили собственный *GOBIN*, добавьте в *PATH* именно его. В новом терминале повторите настройку путей, если она не сохранена в профиле оболочки.

### 01:36 · Плагины и grpcurl

Установите два плагина для генерации кода и *grpcurl* для отправки запросов.

~~~bash
go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.10
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.5.1
go install github.com/fullstorydev/grpcurl/cmd/grpcurl@v1.9.3
~~~

### 01:59 · Создание проекта

Следующие команды создают новый проект в текущем каталоге. Имя модуля *example.com/hello* совпадает с путём импорта в контракте.

~~~bash
mkdir hello && cd hello
go mod init example.com/hello
mkdir -p proto/hello/v1
easyp init --module example.com/hello --root proto
~~~

### 02:40 · Контракт

Скопируйте [hello.proto](proto/hello/v1/hello.proto) в *proto/hello/v1/*. В [protobuf.mod](protobuf.mod) указан корень *proto*, в [easyp.yaml](easyp.yaml) находятся правила линтера и базовая ветка.

~~~bash
easyp lint
~~~

### 03:50 · Генерация

Замените содержимое *easyp.gen.yaml* на [конфигурацию из примера](easyp.gen.yaml). Запускайте команды из корня проекта.

~~~bash
easyp generate
ls gen/hello/v1
~~~

Генератор *go* создаёт типы сообщений, *go-grpc* создаёт клиент и серверный интерфейс. Благодаря *source_relative* путь внутри *gen* повторяет путь от корня *proto*.

### 05:09 · Обработчик

Перенесите [main.go](main.go) в корень проекта. При желании добавьте [main_test.go](main_test.go).

### 06:57 · Сервер и клиент

~~~bash
go get google.golang.org/grpc@v1.75.1 google.golang.org/protobuf@v1.36.10
go mod tidy
gofmt -w main.go
go test ./...
go run .
~~~

Второй терминал

~~~bash
export PATH="${GOBIN:-$(go env GOPATH)/bin}:$PATH"
grpcurl -plaintext 127.0.0.1:50051 list
grpcurl -plaintext -d '{"name":"Маша"}' \
  127.0.0.1:50051 hello.v1.GreeterService/SayHello
grpcurl -plaintext -d '{}' \
  127.0.0.1:50051 hello.v1.GreeterService/SayHello
~~~

Последний вызов должен вернуть *InvalidArgument* с текстом «укажите имя». Это ожидаемая ошибка.

### 08:07 · Сравнение версий

В видео проект *hello* находится в отдельном Git-репозитории с веткой *main*. Здесь используется ветка *master*. Для готового примера в [easyp.yaml](easyp.yaml) указана *master*, поэтому запускать *git init* внутри урока не нужно.

**В клонированном репозитории** из папки *01-grpc-server-go* проверьте исходную схему.

~~~bash
easyp breaking --against master
~~~

**В новом проекте из видео** создайте первый коммит. Для этого в Git должны быть настроены имя и почта.

~~~bash
git init -b main
git status --short
git add .
git commit -m "v1"
easyp breaking --against main
~~~

Теперь в [hello.proto](proto/hello/v1/hello.proto) замените в *SayHelloRequest* строку «string name = 1;» на «string name = 2;». Сохраните файл без коммита. Обе версии примера можно сравнить с последним коммитом текущей ветки.

~~~bash
easyp lint
easyp breaking --against HEAD
echo $?
~~~

Линтер завершится с кодом 0. Проверка совместимости вернёт код 1 и укажет на *FIELD_NO_DELETE*. Старый клиент по-прежнему отправляет имя в поле № 1, а обновлённый сервер ожидает его в поле № 2. Обработчик получит пустую строку.

Верните полю *name* номер 1 и повторите проверку.

~~~bash
easyp breaking --against HEAD
easyp generate
go test ./...
~~~

### 09:35 · Материалы

- [EasyP v1 для Go](https://easyp.tech/docs/cli/generator/examples/go)
- [gRPC для Go](https://grpc.io/docs/languages/go/quickstart/)
- [grpcurl](https://github.com/fullstorydev/grpcurl)

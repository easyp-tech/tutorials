[Все уроки](../README.md) · [Код урока 1](../01-grpc-server-go/) · [Первый урок на YouTube](https://youtu.be/Vht65X5VvU4)

# Урок 02. REST API для gRPC-сервера на Go

Добавим к методу *SayHello* два HTTP-маршрута. В первом случае клиент передаёт имя в JSON, во втором — прямо в адресе. Оба запроса обрабатывает один и тот же [Go-сервис](main.go) из первого урока. [Контракт](proto/hello/v1/hello.proto) остаётся прежним.

| Запрос | Откуда шлюз берёт имя | Ответ сервиса |
| --- | --- | --- |
| POST /v1/hello | Тело <code>{"name":"Маша"}</code> | Привет, Маша! |
| GET /v1/hello/Go | Последняя часть пути | Привет, Go! |
| POST /v1/hello | Пустой объект <code>{}</code> | HTTP 400, «укажите имя» |

## Быстрый запуск

Понадобятся Go 1.25.5 или новее, curl и доступ к сети для первой загрузки зависимостей. В репозитории уже есть [результат генерации](gen/hello/v1/). Чтобы проверить запросы, можно сразу запустить обе программы.

В первом терминале из корня репозитория запустите gRPC-сервер.

~~~bash
cd 02-grpc-gateway
go test ./...
go run .
~~~

Во втором терминале из корня репозитория запустите HTTP-шлюз.

~~~bash
cd 02-grpc-gateway
go run ./cmd/gateway
~~~

Оставьте оба процесса работать. Сервис слушает 127.0.0.1:50051, шлюз — 127.0.0.1:8080. Оба доступны только на локальной машине. Для учебного примера соединение между ними работает без TLS.

В третьем терминале выполните запросы.

~~~bash
curl -i http://127.0.0.1:8080/v1/hello \
  -H 'Content-Type: application/json' \
  -d '{"name":"Маша"}'

curl -i http://127.0.0.1:8080/v1/hello/Go
~~~

Оба запроса вернут HTTP 200. Ответ на POST приведён ниже.

~~~json
{"message":"Привет, Маша!"}
~~~

[GET можно открыть в браузере](http://127.0.0.1:8080/v1/hello/Go). Замените *Go* на своё имя.

## Как повторить урок с первого шага

Дальше можно читать готовый пример или собрать шлюз самостоятельно. Во втором случае создайте копию первого урока из корня репозитория. Все команды ниже запускайте из получившейся папки.

~~~bash
cp -R 01-grpc-server-go hello
cd hello
~~~

### 01:20 · Установите генераторы

Если вы уже прошли первый урок, из этого блока понадобится только последняя команда. Для сборки EasyP v1.3.1 нужен Go 1.26.11 или новее. При настройке *GOTOOLCHAIN=auto* подходящая версия загружается автоматически.

~~~bash
go install github.com/easyp-tech/easyp/cmd/easyp@v1.3.1
go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.10
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.5.1
go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway@v2.27.1
~~~

В Bash или Zsh добавьте каталог утилит Go в путь поиска текущей оболочки и проверьте установку.

~~~bash
bin="$(go env GOBIN)"
export PATH="${bin:-$(go env GOPATH)/bin}:$PATH"
easyp --version
command -v protoc-gen-grpc-gateway
~~~

### 01:42 · Свяжите HTTP с методом

Скопируйте [api.yaml](api.yaml) в каталог рядом с *easyp.gen.yaml*. В поле *selector* укажите полное имя метода из контракта — <code>hello.v1.GreeterService.SayHello</code>. Оно состоит из имени пакета, сервиса и метода.

- Для POST поле <code>body: "*"</code> связывает с JSON-телом все поля, которые не заданы в пути. В нашем запросе это единственное поле *name*.
- Для GET в *additional_bindings* укажите <code>/v1/hello/{name}</code>. Шлюз сам подставит значение из пути в *SayHelloRequest.name*.

### 03:05 · Добавьте плагин в EasyP

В конце списка *plugins* в [easyp.gen.yaml](easyp.gen.yaml) добавьте следующий блок. Сохраните настройки двух плагинов из первого урока.

~~~yaml
  - name: grpc-gateway
    out: gen
    opts:
      paths: source_relative
      grpc_api_configuration: api.yaml
~~~

~~~bash
easyp lint
easyp generate
ls gen/hello/v1
~~~

Рядом с типами сообщений и gRPC-кодом появится [hello.pb.gw.go](gen/hello/v1/hello.pb.gw.go). В нём находятся обработчики и функция *RegisterGreeterServiceHandler*.

Если генератор пишет «HTTP rules without a matching selector», проверьте пакет, сервис и метод в *api.yaml*. Для демонстрации в 03:47 замените *SayHello* на *Typo*. Проверка схемы пройдёт, а генерация завершится ошибкой. Верните правильное имя и снова выполните *easyp generate*.

### 04:09 · Создайте команду шлюза

~~~bash
go get github.com/grpc-ecosystem/grpc-gateway/v2@v2.27.1
mkdir -p cmd/gateway
~~~

Скопируйте [cmd/gateway/main.go](cmd/gateway/main.go) в новый каталог. Создайте [gateway_test.go](gateway_test.go) в корне примера, если хотите проверить оба пути автоматически.

1. *grpc.NewClient* создаёт клиентское соединение с сервисом. Недоступность сервиса может обнаружиться только при первом запросе.
2. *runtime.NewServeMux* создаёт HTTP-маршрутизатор. Сгенерированная функция регистрирует на нём оба маршрута и получает клиентское соединение.
3. *http.Server* принимает запросы на порту 8080 и передаёт их маршрутизатору.

~~~bash
go mod tidy
go test ./...
go build ./...
~~~

Перейдите к [быстрому запуску](#быстрый-запуск). Если собирали решение в *hello*, запускайте обе программы из *hello*. При наличии *grpcurl* можно сравнить ответ с прямым вызовом.

~~~bash
grpcurl -plaintext -d '{"name":"Маша"}' \
  127.0.0.1:50051 hello.v1.GreeterService/SayHello
~~~

### 06:25 · Проверьте ошибки

Отправьте пустой объект.

~~~bash
curl -i http://127.0.0.1:8080/v1/hello \
  -H 'Content-Type: application/json' -d '{}'
~~~

В строке статуса будет HTTP 400 Bad Request. В теле ответа число 3 обозначает gRPC-код *InvalidArgument*.

~~~json
{"code":3,"message":"укажите имя","details":[]}
~~~

Остановите только gRPC-сервер сочетанием Ctrl+C в первом терминале. Повторите GET. В этом примере шлюз возвращает HTTP 503 и gRPC-код 14 (*Unavailable*). Снова запустите *go run .* в первом терминале, дождитесь переподключения и повторите GET. Ожидается HTTP 200. Шлюз всё это время работает.

### 07:34 · Задание

Добавьте GET по адресу <code>/v1/greet/{name}</code>. Оставьте оба прежних маршрута. Запустите *easyp generate*, выполните *go test ./...* и перезапустите шлюз. Проверьте новый путь и повторите два запроса из начала урока.

~~~bash
curl -i http://127.0.0.1:8080/v1/greet/Go
~~~

Ожидается HTTP 200 с сообщением «Привет, Go!». В конце остановите оба процесса сочетанием Ctrl+C в соответствующих терминалах.

[EasyP](https://easyp.tech/) · [gRPC-Gateway](https://github.com/grpc-ecosystem/grpc-gateway) · [gRPC для Go](https://grpc.io/docs/languages/go/)

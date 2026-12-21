# Уроки EasyP

Здесь собраны примеры к видеоурокам по [EasyP](https://github.com/easyp-tech/easyp), Protobuf и gRPC. У каждого урока своя папка с исходным кодом, конфигурацией и инструкцией по запуску.

## Уроки

| № | Урок | Что сделаем |
| --- | --- | --- |
| 01 | [gRPC-сервер на Go с нуля с EasyP v1](01-grpc-server-go/) · [Видео](https://youtu.be/Vht65X5VvU4) | Опишем контракт, сгенерируем код, вызовем сервер через *grpcurl* и найдём несовместимое изменение схемы. |
| 02 | [REST API для gRPC-сервера на Go](02-grpc-gateway/) | Подключим gRPC-Gateway через EasyP, вызовем SayHello через POST и GET и разберём ответы HTTP 400 и 503. |

## Как запустить пример

Клонируйте репозиторий и перейдите в его корень.

~~~bash
git clone https://github.com/easyp-tech/tutorials.git
cd tutorials
~~~

Выберите урок в таблице и следуйте его README. Запускайте тесты и генерацию кода из папки выбранного урока.

[Документация EasyP](https://easyp.tech/) · [Исходный код EasyP](https://github.com/easyp-tech/easyp)

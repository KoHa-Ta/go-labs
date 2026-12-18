# Лабораторная работа 10. Криптография и безопасность в Go

Только стандартная библиотека (Go ≥ 1.22). Запуск из корня проекта.

## Структура
| Папка | Задание |
|---|---|
| `task1/` | Хэширование (MD5, SHA-1, SHA-256, SHA-512) и проверка целостности |
| `task2/` | AES-256-GCM, ключ из пароля через PBKDF2 |
| `task3/` | RSA-2048: ключи в PEM, подпись RSA-PSS, демо «Алиса → Боб» |
| `task4/` | TLS 1.2/1.3 + взаимная аутентификация (mTLS): `certgen`, `server`, `client` |
| `task56/` | REST API: JWT + роли (зад. 5), сессии + CSRF (зад. 6), тесты |
| `internal/kdf/` | PBKDF2-HMAC-SHA256 |

## Задание 1 — хэширование
```
go run ./task1 hash -algo sha256 "hello"
go run ./task1 hash -algo md5 "hello"
go run ./task1 verify -algo sha256 "hello" 2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824
go run ./task1 verify            # интерактивно
```
Хэш-функция превращает данные любой длины в «отпечаток» фиксированной длины; она необратима,
а малейшее изменение входа полностью меняет результат (лавинный эффект). Алгоритмы хранятся в
`map[string]func() hash.Hash`, поэтому добавить новый — одна строка. Сравнение хэшей —
`subtle.ConstantTimeCompare` (без утечки по времени). MD5 и SHA-1 считаются взломанными
для защиты от подделки — оставлены для сравнения и совместимости.

## Задание 2 — AES
```
go run ./task2 encrypt -key "пароль" "секретный текст"
go run ./task2 decrypt -key "пароль" "<base64>"
go run ./task2 demo
```
* Режим **GCM** — аутентифицированное шифрование: шифрует и добавляет тег целостности.
  Неверный ключ или изменённый шифртекст → ошибка, а не «мусор».
* Пароль ≠ ключ AES. Ключ (32 байта = AES-256) выводится через **PBKDF2** (200 000 итераций, случайная соль 16 байт).
* **Nonce** (12 байт) случаен для каждого шифрования; одинаковый текст даёт разный шифртекст. Повторять nonce с одним ключом нельзя.
* Формат вывода: `base64(salt | nonce | ciphertext+tag)` — всё нужное для расшифровки, кроме пароля.

## Задание 3 — асимметричное шифрование и подпись
```
go run ./task3 genkeys -name alice
go run ./task3 sign   -priv keys/alice_private.pem "сообщение"
go run ./task3 verify -pub  keys/alice_public.pem  "сообщение" <подпись>
go run ./task3 demo
```
Подписывают закрытым ключом, проверяют открытым: это доказывает авторство и неизменность
сообщения (шифрование тут не нужно). Сообщение хэшируется SHA-256, хэш подписывается схемой
**RSA-PSS** (современнее PKCS#1 v1.5). Ключи: закрытый — PKCS#8 PEM с правами `0600`,
открытый — PKIX PEM. `demo` показывает: верная подпись, изменённый текст, подпись чужим ключом, обмен в обе стороны.

## Задание 4 — TLS и взаимная аутентификация
```
go run ./task4/certgen                       # создаёт certs/ (CA, сервер, клиент, «злоумышленник»)
go run ./task4/server -addr 127.0.0.1:8443   # терминал 1
go run ./task4/client -addr 127.0.0.1:8443 -msg "привет"          # успех
go run ./task4/client -addr 127.0.0.1:8443 -cert certs/intruder.crt -key certs/intruder.key   # отказ сервера
go run ./task4/client -addr 127.0.0.1:8443 -server-name evil.example                           # отказ клиента
```
* **certgen** строит мини-PKI: корневой CA подписывает сертификаты сервера (SAN: `localhost`, `127.0.0.1`) и клиента.
* **Сервер**: `ClientAuth: tls.RequireAndVerifyClientCert` + `ClientCAs` — без сертификата от нашего CA соединение не устанавливается.
* **Клиент**: `RootCAs` (доверяем только своему CA) и `ServerName` (имя проверяется по SAN). `InsecureSkipVerify` не используется.
* `MinVersion: TLS 1.2`; в итоге согласуется TLS 1.3. После рукопожатия сервер видит CN клиента.
* Свой TCP-сервер из прошлых работ переделывается так же: `net.Listen` → `tls.Listen(…, cfg)`, `net.Dial` → `tls.Dial(…, cfg)`; остальной код с `conn` не меняется.

## Задания 5 и 6 — защищённый REST API
```
go run ./task56 -addr :8080     # admin/admin123 (роль admin), alice/alice123 (роль user)
go test ./task56 -v             # проверка всех сценариев
```
### Задание 5. JWT и роли
```
TOKEN=$(curl -s localhost:8080/api/login -d '{"username":"alice","password":"alice123"}' | jq -r .token)
curl localhost:8080/api/profile -H "Authorization: Bearer $TOKEN"        # 200
curl localhost:8080/api/admin/users -H "Authorization: Bearer $TOKEN"    # 403 (роль user)
curl localhost:8080/api/profile -H "Authorization: Bearer abc.def.ghi"   # 401
```
JWT = `base64(header).base64(payload).HMAC-SHA256(подпись)`. Сервер ничего не хранит: токен
проверяется по подписи и сроку `exp` (15 минут). Защита от типичных атак: алгоритм жёстко HS256
(отклоняется `alg:none`), подпись проверяется до чтения payload, подмена роли в payload ломает подпись.
Коды: **401** — не аутентифицирован/плохой токен; **403** — аутентифицирован, но роль не подходит.
Middleware: `jwtAuth` → `requireRole("admin")`.

### Задание 6. Сессии и CSRF
```
curl -c jar -s localhost:8080/session/login -d '{"username":"alice","password":"alice123"}'   # вернёт csrf_token
curl -b jar localhost:8080/session/notes -d '{"text":"hi"}'                                   # 403 — нет CSRF
curl -b jar localhost:8080/session/notes -H "X-CSRF-Token: <token>" -d '{"text":"hi"}'        # 201
```
* **Сессия**: ID (32 случайных байта) лежит в cookie, данные — на сервере. Cookie: `HttpOnly`, `SameSite=Strict`, `Secure` (флаг `-secure-cookie` под HTTPS). TTL 30 мин (скользящий), logout удаляет сессию, при входе выдаётся новый ID (против session fixation).
* **CSRF** — атака, когда чужой сайт заставляет браузер отправить запрос с вашей cookie. Три слоя защиты: `SameSite=Strict`; токен-синхронизатор (`X-CSRF-Token` обязан совпасть с токеном сессии для POST/DELETE); проверка заголовка `Origin`.
* JWT в заголовке `Authorization` от CSRF не страдает (браузер сам его не добавляет) — поэтому CSRF-защита нужна именно для cookie-сессий.


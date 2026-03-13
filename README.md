# ПРОЗЕМЛЯ bot

Telegram-бот для выдачи `geojson` по кадастровому номеру и базовой навигации по материалам.

## Что уже готово
- Команды `/start`, `/help`, `/status`, `/partners`.
- Кнопочное меню для основных разделов.
- Проверка формата кадастрового номера.
- Выдача `.geojson` по шаблону `<кадастр>.geojson` из папки с данными.
- Информационные блоки: рекомендации, право, обратная связь.

## Быстрый старт (локально)
1. Скопируйте пример окружения:
   ```bash
   cp .env.example .env
   ```
2. Заполните `TELEGRAM_BOT_TOKEN` в `.env`.
3. Подготовьте папку с geojson (по умолчанию `./data/geojson`).
4. Запустите:
   ```bash
   set -a && source .env && set +a
   go run .
   ```

## Запуск на хостинге (рекомендуется: Docker Compose)
1. Установите Docker и Docker Compose plugin.
2. В каталоге проекта:
   ```bash
   cp .env.example .env
   mkdir -p data/geojson
   ```
3. Заполните `.env` (обязательно `TELEGRAM_BOT_TOKEN`).
4. Положите файлы `*.geojson` в `data/geojson`.
5. Запустите:
   ```bash
   docker compose up -d --build
   ```
6. Проверка и логи:
   ```bash
   docker compose ps
   docker compose logs -f prozemlya-bot
   ```

## Запуск на VPS без Docker (systemd)
1. Соберите бинарник:
   ```bash
   go build -o prozemlya-bot .
   ```
2. На сервере создайте каталог `/opt/prozemlya-bot` и скопируйте туда:
   - `prozemlya-bot`
   - `.env`
   - папку с geojson
3. Создайте пользователя:
   ```bash
   sudo useradd -r -s /usr/sbin/nologin prozemlya
   sudo chown -R prozemlya:prozemlya /opt/prozemlya-bot
   ```
4. Скопируйте сервис:
   ```bash
   sudo cp deploy/prozemlya-bot.service /etc/systemd/system/prozemlya-bot.service
   sudo systemctl daemon-reload
   sudo systemctl enable --now prozemlya-bot
   ```
5. Проверка:
   ```bash
   systemctl status prozemlya-bot
   journalctl -u prozemlya-bot -f
   ```

## Что посмотреть у партнёров (бенчмарк)
- Публичная кадастровая карта: удобный просмотр границ и слоёв.
- Сервисы объявлений о недвижимости: сравнение и фильтрация участков.
- Юридические платформы: чек-листы рисков и документальные шаблоны.

## Что добавить следующим шагом
- Предпросмотр участка на карте (скрин/тайл по кадастру).
- Карточка участка в PDF.
- Чек-лист рисков с балльной оценкой.
- Метрики и алерты (uptime + ошибки отправки документов).

💼 Invest Portfolio — CS2 Investment Tracker

Invest Portfolio — это веб-приложение для отслеживания инвестиций в скины CS2.
Оно позволяет добавлять покупки, отслеживать текущую рыночную цену, рассчитывать прибыль/убыток и управлять своим портфелем.

Проект написан на Go с использованием PostgreSQL, Docker и чистой архитектуры.
Включает фоновое обновление цен через внешние API, автодополнение названий скинов и выбор валюты.
🚀 Основные возможности

    Добавление покупок — сохраняйте предмет, цену, количество и площадку покупки.

    Автодополнение названий — поиск скинов через Skinport API с подстановкой цены.

    Текущая рыночная цена — автоматическое обновление цен каждые 5 минут.

    Расчёт прибыли — зелёным/красным цветом показывает доходность каждой позиции.

    Выбор валюты — USD, EUR, RUB с сохранением выбора в браузере.

    Управление портфелем — просмотр всех покупок в удобной таблице.

    Фоновый воркер — горутина обновляет цены асинхронно, не блокируя интерфейс.

    Graceful shutdown — корректное завершение при остановке сервера.

🛠 Технологический стек
Компонент	Технология
Язык	Go 1.24
Веб-фреймворк	Chi (роутер)
База данных	PostgreSQL 17
Драйвер БД	pgx
Миграции	golang-migrate
Контейнеризация	Docker + Docker Compose
HTTP-клиент	net/http (внешние API)
Фронтенд	HTML, CSS, Vanilla JS (без фреймворков)
API для цен	Skinport API
📁 Архитектура проекта

Проект построен на слоёной архитектуре:
text

invest_potfolio/
├── cmd/                   # Точки входа
│   ├── app/               # HTTP-сервер
│   └── migrate/           # Утилита для миграций
├── internal/              # Внутренние пакеты
│   ├── handler/           # HTTP-обработчики
│   ├── service/           # Бизнес-логика
│   ├── repository/        # Работа с БД
│   ├── model/             # Структуры данных
│   └── pricefetcher/      # Внешние API (Skinport, мок)
├── migrations/            # SQL-миграции
├── web/                   # Статические файлы (HTML, CSS, JS)
├── pkg/                   # Переиспользуемые утилиты
│   ├── db/                # Подключение к БД
│   └── logger/            # Логирование
├── docker-compose.yml     # Контейнеризация
├── Dockerfile             # Сборка образа
├── Makefile               # Команды для разработки
└── .env                   # Переменные окружения

🔧 Установка и запуск
1. Клонируйте репозиторий
bash

git clone https://github.com/your-username/invest_potfolio.git
cd invest_potfolio

2. Настройте переменные окружения

Создайте файл .env:
env

POSTGRES_PASSWORD=your_password
POSTGRES_USER=postgres
POSTGRES_DB=invest_portfolio
DATABASE_URL=postgres://postgres:your_password@postgres_db:5432/invest_portfolio?sslmode=disable
PORT=8080

3. Запустите проект через Docker
bash

make docker-up

4. Откройте в браузере
text

http://localhost:8080

📌 Доступные Makefile-команды
Команда	Описание
make docker-up	Запустить всё в Docker
make docker-down	Остановить контейнеры
make run	Запустить Go-сервер локально
make migrate-up	Применить миграции
make migrate-down	Откатить миграции
make build	Собрать бинарники
make clean	Полная очистка (удаление томов)
📡 API-эндпоинты
Метод	URL	Описание
GET	/health	Проверка работоспособности
POST	/purchases	Добавить покупку
GET	/purchases	Получить список покупок
GET	/purchases/{id}/profit	Прибыль (с запросом к API)
GET	/purchases/{id}/profit/cached	Прибыль (из кэша)
GET	/search?q=...	Поиск скинов (с валютой)

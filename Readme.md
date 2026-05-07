# REST API Task Manager (Golang)

Это мой первый полноценный REST API на языке Go. Проект представляет собой менеджер задач с сохранением данных в базу PostgreSQL.

## Что умеет проект (CRUD):
* Create: Создание задач через POST-запрос.
* Read: Получение списка всех задач через GET.
* Update: Обновление текста или статуса задачи через PUT.
* Delete: Удаление задач из базы через DELETE.

## Технологии:
* **Язык:** Go 
* **База данных:** PostgreSQL (запущена в Docker)
* **Роутер:**   http.ServeMux
* **Окружение:** Docker Compose, .env

## Как запустить у себя:

* Создайте файл .env заполните переменные своими значениями из файла .env.example  
* Запусти всё одной командой: docker-compose up --build -d
* Необходимо далее открыть Браузер или Postman ввести: http://localhost:9999 

        GET /tasks Список всех задач

        POST /tasks Создать задачу (нужен JSON в Body)

        DELETE /tasks/id Удалить по ID

* Пример JSON для POST /tasks:

        {
            "title": "Купить хлеб",
            "description": "Нужен черный и батон",
            "status": "new"
        }
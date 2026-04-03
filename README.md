# Bookstore REST API - Gin + GORM + PostgreSQL

Полноценный REST API для управления книгами, авторами и категориями с использованием **Gin**, **GORM** и **PostgreSQL**.

## 🚀 Технологии

- **Go 1.21**
- **Gin Framework** - веб-фреймворк
- **GORM** - ORM для работы с БД
- **PostgreSQL** - реляционная база данных

## 📦 Установка

### 1. Установка PostgreSQL

**macOS:**
```bash
brew install postgresql
brew services start postgresql
```

**Ubuntu/Debian:**
```bash
sudo apt update
sudo apt install postgresql postgresql-contrib
sudo systemctl start postgresql
```

**Windows:**
Скачай с https://www.postgresql.org/download/windows/

### 2. Создание базы данных

```bash
# Войти в PostgreSQL
psql -U postgres

# Создать базу данных
CREATE DATABASE bookstore;

# Выйти
\q
```

### 3. Установка зависимостей

```bash
go mod download
```

### 4. Настройка подключения

Отредактируй `database/database.go` если нужно изменить параметры подключения:

```go
dsn := "host=localhost user=postgres password=postgres dbname=bookstore port=5432 sslmode=disable"
```

### 5. Запуск

```bash
go run main.go
```

Сервер запустится на `http://localhost:8080`

---

## 📋 API Endpoints (10 штук)

### Authors (5 endpoints)

#### 1. GET /authors
Получить всех авторов с их книгами

```bash
curl http://localhost:8080/authors
```

**Ответ:**
```json
[
  {
    "ID": 1,
    "CreatedAt": "2024-01-01T00:00:00Z",
    "UpdatedAt": "2024-01-01T00:00:00Z",
    "DeletedAt": null,
    "name": "Robert Martin",
    "email": "robert@example.com",
    "books": [
      {
        "ID": 1,
        "title": "Clean Code",
        "price": 45.00
      }
    ]
  }
]
```

#### 2. POST /authors
Создать нового автора

```bash
curl -X POST http://localhost:8080/authors \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Robert Martin",
    "email": "robert@example.com"
  }'
```

#### 3. GET /authors/:id
Получить автора по ID с его книгами

```bash
curl http://localhost:8080/authors/1
```

#### 4. PUT /authors/:id
Обновить автора

```bash
curl -X PUT http://localhost:8080/authors/1 \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Robert C. Martin",
    "email": "uncle.bob@example.com"
  }'
```

#### 5. DELETE /authors/:id
Удалить автора

```bash
curl -X DELETE http://localhost:8080/authors/1
```

---

### Categories (3 endpoints)

#### 6. GET /categories
Получить все категории с их книгами

```bash
curl http://localhost:8080/categories
```

#### 7. POST /categories
Создать новую категорию

```bash
curl -X POST http://localhost:8080/categories \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Programming"
  }'
```

#### 8. GET /categories/:id
Получить категорию по ID с её книгами

```bash
curl http://localhost:8080/categories/1
```

---

### Books (5 endpoints)

#### 9. GET /books
Получить все книги с авторами и категориями

**С фильтрами:**
```bash
# Все книги
curl http://localhost:8080/books

# Книги по категории
curl http://localhost:8080/books?category=1

# Книги по автору
curl http://localhost:8080/books?author=1
```

**Ответ:**
```json
[
  {
    "ID": 1,
    "CreatedAt": "2024-01-01T00:00:00Z",
    "UpdatedAt": "2024-01-01T00:00:00Z",
    "DeletedAt": null,
    "title": "Clean Code",
    "isbn": "978-0132350884",
    "price": 45.00,
    "stock": 10,
    "author_id": 1,
    "author": {
      "ID": 1,
      "name": "Robert Martin"
    },
    "category_id": 1,
    "category": {
      "ID": 1,
      "name": "Programming"
    }
  }
]
```

#### 10. POST /books
Создать новую книгу

```bash
curl -X POST http://localhost:8080/books \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Clean Code",
    "isbn": "978-0132350884",
    "price": 45.00,
    "stock": 10,
    "author_id": 1,
    "category_id": 1
  }'
```

#### 11. GET /books/:id
Получить книгу по ID

```bash
curl http://localhost:8080/books/1
```

#### 12. PUT /books/:id
Обновить книгу

```bash
curl -X PUT http://localhost:8080/books/1 \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Clean Code - 2nd Edition",
    "isbn": "978-0132350884",
    "price": 49.99,
    "stock": 15,
    "author_id": 1,
    "category_id": 1
  }'
```

#### 13. DELETE /books/:id
Удалить книгу

```bash
curl -X DELETE http://localhost:8080/books/1
```

---

## 🎯 Полный пример использования

```bash
# 1. Создать автора
curl -X POST http://localhost:8080/authors \
  -H "Content-Type: application/json" \
  -d '{"name":"Robert Martin","email":"robert@example.com"}'

# 2. Создать категорию
curl -X POST http://localhost:8080/categories \
  -H "Content-Type: application/json" \
  -d '{"name":"Programming"}'

# 3. Создать книгу
curl -X POST http://localhost:8080/books \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Clean Code",
    "isbn": "978-0132350884",
    "price": 45.00,
    "stock": 10,
    "author_id": 1,
    "category_id": 1
  }'

# 4. Получить все книги
curl http://localhost:8080/books

# 5. Получить книги по категории
curl http://localhost:8080/books?category=1

# 6. Получить автора с его книгами
curl http://localhost:8080/authors/1

# 7. Обновить книгу
curl -X PUT http://localhost:8080/books/1 \
  -H "Content-Type: application/json" \
  -d '{"title":"Clean Code 2nd","price":49.99,"author_id":1,"category_id":1}'

# 8. Удалить книгу
curl -X DELETE http://localhost:8080/books/1
```

---

## 📁 Структура проекта

```
bookstore-gorm/
├── main.go                    # Точка входа
├── go.mod                     # Зависимости
├── database/
│   └── database.go           # Подключение к PostgreSQL
├── models/
│   └── models.go             # GORM модели (Author, Category, Book)
└── handlers/
    ├── author_handler.go     # CRUD для авторов
    ├── category_handler.go   # CRUD для категорий
    └── book_handler.go       # CRUD для книг
```

---

## 🔑 Особенности GORM

### 1. Автоматические поля

GORM автоматически добавляет:
- `ID` (primary key)
- `CreatedAt` (timestamp создания)
- `UpdatedAt` (timestamp обновления)
- `DeletedAt` (soft delete)

### 2. Relationships (связи)

**One-to-Many:**
```go
type Author struct {
    gorm.Model
    Name  string
    Books []Book `gorm:"foreignKey:AuthorID"`
}

type Book struct {
    gorm.Model
    Title    string
    AuthorID uint
    Author   Author
}
```

### 3. Preload (загрузка связанных данных)

```go
// Без Preload - author будет пустой
db.Find(&books)

// С Preload - author загрузится
db.Preload("Author").Find(&books)

// Множественный Preload
db.Preload("Author").Preload("Category").Find(&books)
```

### 4. Миграции

```go
db.AutoMigrate(&Author{}, &Category{}, &Book{})
```

GORM автоматически создаст таблицы:
- `authors`
- `categories`
- `books`

### 5. CRUD операции

```go
// Create
db.Create(&book)

// Read
db.First(&book, 1)
db.Find(&books)

// Update
db.Save(&book)
db.Model(&book).Update("Price", 49.99)

// Delete (soft delete)
db.Delete(&book)

// Permanent delete
db.Unscoped().Delete(&book)
```

### 6. Where условия

```go
db.Where("price > ?", 30).Find(&books)
db.Where("author_id = ?", 1).Find(&books)
```

---

## ✅ Функции

✅ **10+ API endpoints**  
✅ **CRUD операции** для всех сущностей  
✅ **PostgreSQL** база данных  
✅ **GORM ORM** для работы с БД  
✅ **Relationships** (Author → Books, Category → Books)  
✅ **Preload** для загрузки связанных данных  
✅ **Автоматические миграции**  
✅ **Валидация** через Gin binding  
✅ **Фильтрация** по категории и автору  
✅ **Soft Delete** (записи помечаются как удаленные)  

---

## 🐛 Troubleshooting

### Ошибка подключения к PostgreSQL

```
Failed to connect to database: dial tcp [::1]:5432: connect: connection refused
```

**Решение:**
1. Убедись что PostgreSQL запущен:
```bash
# macOS
brew services list

# Ubuntu
sudo systemctl status postgresql
```

2. Проверь параметры подключения в `database/database.go`

### Ошибка миграции

```
Migration failed: ERROR: relation "authors" already exists
```

**Решение:**
Удали все таблицы и запусти снова:
```sql
DROP TABLE IF EXISTS books, authors, categories;
```

---

## 📚 Полезные GORM методы

```go
// Поиск по ID
db.First(&user, 1)

// Поиск по условию
db.First(&user, "email = ?", "test@example.com")

// Получить все записи
db.Find(&users)

// Где цена больше 30
db.Where("price > ?", 30).Find(&books)

// Сортировка
db.Order("created_at desc").Find(&books)

// Лимит
db.Limit(10).Find(&books)

// Пагинация
db.Offset(10).Limit(10).Find(&books)

// Подсчет
var count int64
db.Model(&Book{}).Count(&count)
```

---

## 🎓 Что изучено

1. ✅ Подключение к PostgreSQL через GORM
2. ✅ Определение моделей с GORM tags
3. ✅ Автоматические миграции
4. ✅ CRUD операции
5. ✅ Relationships (One-to-Many)
6. ✅ Preload для связанных данных
7. ✅ Фильтрация и поиск
8. ✅ Soft Delete
9. ✅ Валидация данных
10. ✅ Интеграция Gin + GORM

---

## 📖 Дополнительные ресурсы

- [GORM Docs](https://gorm.io/docs/)
- [Gin Docs](https://gin-gonic.com/docs/)
- [PostgreSQL Docs](https://www.postgresql.org/docs/)

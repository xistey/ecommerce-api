# E-commerce API

A RESTful e-commerce API built with Go and SQLite.

## Features

- Product management (CRUD)
- Order management
- SQLite database
- CORS enabled
- Clean architecture with packages

## Endpoints

| Method | Path           | Description        |
|--------|---------------|--------------------|
| GET    | /products     | List all products  |
| POST   | /products     | Create a product   |
| GET    | /products/:id | Get a product      |

## Usage

```bash
go mod tidy
go run cmd/server/main.go
```

## Example

```bash
curl http://localhost:3003/products
curl -X POST http://localhost:3003/products \
  -H "Content-Type: application/json" \
  -d '{"name":"Notebook","price":3500.00,"stock":10}'
```

## License

MIT

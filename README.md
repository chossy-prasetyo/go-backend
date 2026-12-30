<p align="center">
  <img src="https://raw.githubusercontent.com/golang-samples/gopher-vector/master/gopher.png" alt="Go Gopher" height="140">
</p>

## Description

Backend application for manage contact. User can register & login, create contacts and add addresses for each contact.

## Tech Stack

Go, MySQL, Gorm, Golang-Migrate, Viper, Httprouter, Validator, Testify

## API Specification

Look at docs directory, there are specifications for all API

```text
User API
- Register
- Login
- Get
- Update
- Logout

Contact API
- Create
- Update
- Delete
- Find By Id
- Search

Address API
- Create
- Update
- Delete
- Find By Id
- Find All
```

## Directory

```text
├── main.go
├── app/
│   ├── config.go
│   ├── database.go
│   ├── validator.go
│   └── web.go
├── middleware/
│   ├── error_middleware.go
│   └── auth_middleware.go
├── route/
│   ├── router.go
│   ├── public_api.go
│   └── api.go
├── helper/
│   ├── error.go
│   ├── json.go
│   └── response.go
├── user/
│   ├── user_controller.go
│   ├── user_service.go
│   ├── user_repository.go
│   ├── user_dto.go
│   └── user_model.go
├── contact/
│   ├── contact_controller.go
│   ├── contact_service.go
│   ├── contact_repository.go
│   ├── contact_dto.go
│   └── contact_model.go
└── address/
    ├── address_controller.go
    ├── address_service.go
    ├── address_repository.go
    ├── address_dto.go
    └── address_model.go
```

## Project Setup

```bash
# install golang-migrate CLI (only if not yet installed)
$ go install -tags 'mysql' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

# install dependencies
$ go mod install

# make one database in mysql

# set DATABASE_CONN at config.env

# run migration (write with real connection)
$ migrate -database "mysql://user:password@tcp(host:port)/database-name" -path db/migrations up

# set APP_PORT at config.env

# run project
$ go run main.go

# run tests
$ cd test
$ go test -v -count=1
```
# Bookmark Server

This is the backend server for the Rememberly bookmarking application. It is a Go application that provides a RESTful API for managing bookmarks.

## Features

*   Create, Read, Update, and Delete bookmarks.
*   Scrapes bookmark URLs to fetch metadata.
*   Stores bookmark data in a MongoDB database.

## Getting Started

### Prerequisites

*   Go
*   MongoDB
*   Make

### Installation

1.  Initialize the project and install dependencies:

    ```sh
    make init
    ```

### Running the Server

To run the server, use the following command:

```sh
make go-run
```

The server will start on `http://localhost:8080`.

### Testing

To run the unit tests, use the following command:

```sh
make go-test
```

To generate an HTML test coverage report, use:

```sh
make go-test-html
```

This will create a `coverage.html` file in the root of the `bookmark_server` directory.

## Development

### Code Formatting and Linting

The `go-clean` command is useful for maintaining code quality. It formats your code, runs `go vet`, tidies dependencies, and regenerates the API documentation. It's good practice to run this command before committing changes.

```sh
make go-clean
```

### API Documentation

This project uses Swagger for API documentation. The documentation is generated from code comments. To regenerate the documentation, run:

```sh
make docs
```

The generated Swagger JSON can be found at `docs/swagger.json`.

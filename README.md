# MDNotes

A simple markdown notes web application with a clean interface for viewing and managing your markdown notes.

## Features

- View and browse markdown notes
- Create new notes
- Edit existing notes
- Clean, responsive web interface
- RESTful API for programmatic access
- Real-time updates

## Installation

1. Clone the repository:
   ```bash
   git clone https://github.com/zozole1818/mdnotes.git
   cd mdnotes
   ```

2. Build the application:
   ```bash
   go build -o mdnotes
   ```

## Usage

### Running the Server

Start the server with default settings:
```bash
./mdnotes
```

Or specify a port and custom notes directory:
```bash
./mdnotes -p 9000 -dir /path/to/your/notes
```

By default, the server runs on `http://localhost:8080`

### Web Interface

Access the web interface at `http://localhost:8080/ui/notes`

### API Endpoints

- `GET /api/quotes` - Get a random quote
- `GET /api/notes` - List all notes
- `GET /api/notes/{name}` - Get a specific note
- `PUT /api/notes/{name}` - Create or update a note

## Project Structure

```
.
├── internal/
│   ├── handlers/      # HTTP request handlers
│   └── notes/         # Core business logic
├── templates/         # HTML templates
├── main.go            # Application entry point
└── README.md          # This file
```
## Configuration

The application can be configured using two flags:

- `-dir`: Path to your notes directory (default: `C:\Users\Zuzanna\funspace\chectsheet`)
- `-p`: Port to expose API (default: 8080)

## License

This project is licensed under the terms of the MIT license. See the [LICENSE](LICENSE) file for details.

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## Author

[zozole1818] - [GitHub Profile](https://github.com/zozole1818)
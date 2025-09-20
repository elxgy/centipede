# Examples

This directory contains example code and usage patterns for Centipede.

## Basic Usage Examples

### 1. Quick Start

```bash
```bash
# 1. Setup environment and install dependencies
make setup
make init-project
```

# 2. Create your .env file from the example
cp .env.example .env
# (Remember to add your GEMINI_API_KEY to the .env file for the 'ask' command)

# 3. Build the application
make build

# 4. Index your Go or Python project
# This command is incremental - it will be fast on subsequent runs!
./build/centipede index .

# 5. Search your code for functions, keywords, etc.
./build/centipede search "CreateBleveIndexer"
./build/centipede search "funcname:main"
```

### 2. Configuration Example

The main configuration is handled in `config.yaml` at the root of the project.

```yaml
# config.yaml
project:
  root_path: "."
  exclude_patterns:
    - "vendor/*"
    - "*.test"
    - ".git/*"
  
indexing:
  batch_size: 100
  max_file_size: 1048576  # 1MB
  languages:
    - go
    - python
  
search:
  max_results: 50
  
ai:
  model: "gemini-2.5-flash"
```

### 3. Search Patterns

```bash
# Search for function definitions containing "Auth"
./build/centipede search "Auth"

# Search for content related to database connections
./build/centipede search "database connection"

# Search for a specific function name
./build/centipede search "funcname:CreateSQLiteStore"
```

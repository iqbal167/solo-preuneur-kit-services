# PgAdmin Configuration

Auto-configured PgAdmin setup for development database access.

## 📁 Files

- `pgadmin-servers.json` - Pre-configured server connections
- `pgpassfile` - Auto-generated password file for seamless login
- `pgpassfile.template` - Template for password file
- `generate-pgpass.sh` - Script to generate password file from .env

## 🚀 Usage

### Automatic Setup
```bash
# Start development stack (auto-generates pgpassfile)
make docker-up
```

### Manual Setup
```bash
# Generate password file manually
./scripts/pgadmin/generate-pgpass.sh

# Start PgAdmin
docker-compose -f docker-compose-dev.yml up pgadmin
```

## 🔐 Access

- **URL**: http://localhost:5050
- **Email**: admin@admin.com
- **Password**: admin

## 📊 Pre-configured Connections

### Solo Preneur Kit DB
- **Host**: postgres (Docker internal)
- **Port**: 5432
- **Database**: Uses `DB_NAME` from .env
- **Username**: Uses `DB_USER` from .env
- **Password**: Auto-loaded from pgpassfile

## 🔧 Configuration

### Environment Variables
```bash
# .env file
DB_NAME=solo_preneur_db
DB_USER=postgres
DB_PASSWORD=postgres
```

### Password File Format
```
# pgpassfile format: hostname:port:database:username:password
postgres:5432:*:postgres:postgres
```

## 🛠️ Customization

### Add New Server
1. Edit `pgadmin-servers.json`
2. Add new server configuration
3. Update `pgpassfile` if needed
4. Restart PgAdmin container

### Change Credentials
1. Update `.env` file
2. Run `./scripts/pgadmin/generate-pgpass.sh`
3. Restart containers: `make docker-down && make docker-up`

## 🔍 Troubleshooting

### Connection Issues
```bash
# Check if postgres is running
docker-compose -f docker-compose-dev.yml ps postgres

# Check logs
docker-compose -f docker-compose-dev.yml logs postgres
docker-compose -f docker-compose-dev.yml logs pgadmin
```

### Password Issues
```bash
# Regenerate password file
./scripts/pgadmin/generate-pgpass.sh

# Check file content
cat scripts/pgadmin/pgpassfile
```

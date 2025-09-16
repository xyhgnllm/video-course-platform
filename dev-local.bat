@echo off
echo Starting Video Course Platform Local Development...

REM Create .env file if it doesn't exist
if not exist .env (
    echo Creating .env file from template...
    copy .env.example .env
)

REM Start PostgreSQL with Docker
echo Starting PostgreSQL database...
docker-compose up postgres -d

REM Wait for database to be ready
echo Waiting for database to be ready...
timeout /t 5 /nobreak >nul

REM Install Go dependencies
echo Installing Go dependencies...
go mod tidy

REM Install frontend dependencies
echo Installing frontend dependencies...
cd frontend
call npm install
cd ..

echo.
echo ========================================
echo Local development environment is ready!
echo ========================================
echo.
echo To start the backend:
echo   go run cmd/server/main.go
echo.
echo To start the frontend (in another terminal):
echo   cd frontend
echo   npm run dev
echo.
echo Database is running on localhost:5432
echo Backend will run on localhost:8080
echo Frontend will run on localhost:3000
echo.

pause
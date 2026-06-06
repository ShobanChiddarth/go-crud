docker run -it --rm --name postgres16 -p 127.0.0.1:5432:5432 -e POSTGRES_DB=go-crud -e POSTGRES_USER=admin -e POSTGRES_PASSWORD='admin@123' postgres:16-bookworm


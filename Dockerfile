FROM node:24-alpine AS frontend
WORKDIR /build
COPY web/package*.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

FROM golang:1.27-alpine AS backend
WORKDIR /build
COPY api/go.mod api/go.sum ./
RUN go mod download
COPY api/ ./
RUN CGO_ENABLED=0 go build -trimpath -o /santillan .

FROM alpine:3.23
WORKDIR /app
COPY --from=backend /santillan /app/santillan
COPY --from=frontend /build/build /app/web
USER 10001:10001
EXPOSE 8080
ENTRYPOINT ["/app/santillan"]

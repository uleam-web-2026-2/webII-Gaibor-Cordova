FROM golang:1.27 AS compilacion
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /pagos .

FROM gcr.io/distroless/static-debian12
COPY --from=compilacion /pagos /pagos
CMD ["/pagos"]
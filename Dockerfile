FROM golang:1.25

ENV TZ=Asia/Shanghai
ENV GOTOOLCHAIN=local

WORKDIR /app
COPY go.mod ./
RUN go mod download

COPY . .
RUN go build ./...

CMD ["bash"]

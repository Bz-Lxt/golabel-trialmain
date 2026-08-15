FROM golang:1.25
ENV TZ=Asia/Shanghai
WORKDIR /app
COPY go.mod ./
COPY . .
RUN go build ./...
CMD ["bash"]

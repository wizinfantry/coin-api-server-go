# 빌드 스테이지: Go 애플리케이션을 빌드합니다.
FROM golang:1.22-alpine AS builder

# 작업 디렉토리를 설정합니다.
WORKDIR /app

# Go 모듈 파일을 복사하고 의존성을 다운로드합니다.
COPY go.mod .
COPY go.sum .
RUN go mod download

# 애플리케이션 소스 코드를 복사합니다.
COPY . .

# CGO를 비활성화하고 Linux용으로 빌드합니다.
# -o 옵션으로 실행 파일 이름을 지정합니다.
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o coin-api-server-linux ./cmd/main.go

# 최종 실행 스테이지: 가벼운 기본 이미지를 사용합니다.
FROM alpine:latest

# 타임존 데이터를 설치합니다 (필요한 경우).
RUN apk add --no-cache tzdata

# 작업 디렉토리를 설정합니다.
WORKDIR /root/

# 빌드 스테이지에서 생성된 실행 파일을 복사합니다.
COPY --from=builder /app/coin-api-server-linux .

# 애플리케이션이 사용할 포트를 노출합니다 (애플리케이션이 해당 포트를 리스닝해야 함).
EXPOSE 11809

# 컨테이너 시작 시 실행될 명령어를 정의합니다.
CMD ["./coin-api-server-linux"]
# Coin API Server (GoLang)

[English](README.md) | [한국어](README.ko.md)

**참고**: 이 프로젝트는 Go 언어로 구현된 코인 API 서버의 **참고용/예시 구현**입니다. 실제 프로덕션 환경에 배포하기 위해서는 추가적인 보안, 성능 최적화 및 운영 고려 사항이 필요합니다.

**이 프로젝트는 순수한 교육용 목적이며, 데이터베이스가 없으면 작동하지 않습니다.** Go 언어로 REST API를 만들고자 하는 사용자나 BNB 코인 활용에 관심 있는 사용자분들께 참고 자료가 되기를 바랍니다.

이 API 서버는 Go 언어로 개발된 코인 API 서버입니다. 사용자 관리, 제트톤 코인(Jetton Coin) 및 칩(Chips) 관련 기능, 지갑 관리, 가스(Gas) 관련 기능 등을 제공합니다.

## 목차
- [프로젝트 개요](#프로젝트-개요)
- [주요 기능](#주요-기능)
- [사전 준비 사항](#사전-준비-사항)
- [데이터베이스 설정](#데이터베이스-설정)
- [로컬 개발 환경 설정](#로컬-개발-환경-설정)
- [Docker를 이용한 배포](#docker를-이용한-배포)
- [Kubernetes를 이용한 배포](#kubernetes를-이용한-배포)
- [API 엔드포인트 예시](#api-엔드포인트-예시)

## 프로젝트 개요
이 API 서버는 블록체인 기반의 코인 및 게임 내 칩 시스템을 관리하기 위한 백엔드 서비스를 제공합니다. Go 언어와 Gin 프레임워크를 사용하여 개발되었으며, MySQL 데이터베이스를 사용합니다.

## 주요 기능
- 사용자 동기화 및 관리
- 제트톤 코인 잔액, 입출금, 입출금 내역 관리
- 지갑 등록, 업데이트, 정보 조회, 잔액 조회, 송금
- 가스 잔액, 수수료, 입금, 입금 내역 관리
- 칩 구매, 제트톤 코인으로 전환, 전환 내역 조회
- 제트톤/칩 상품 조회

## 사전 준비 사항
- **Go**: Go 1.24 이상 버전
- **Git**: 소스 코드 관리를 위한 Git
- **Docker**: 컨테이너 기반 배포를 위한 Docker
- **MySQL**: 데이터베이스 서버 (외부에서 접근 가능해야 함)

## 데이터베이스 설정

**중요**: 이 프로젝트는 소스 코드만 참고용으로 제공되며, **실제 데이터베이스는 오픈되어 있지 않습니다.** 아래 데이터베이스 연결 정보는 애플리케이션이 작동하기 위한 설정 예시이며, 사용자 환경에 맞는 데이터베이스를 직접 구성해야 합니다.

애플리케이션은 데이터베이스 연결 정보를 환경 변수에서 읽어옵니다. 다음 환경 변수들을 설정해야 합니다.

| 환경 변수     | 설명                               |
|---------------|------------------------------------|
| `DB_USER`     | MySQL 사용자 이름                  |
| `DB_PASSWORD` | MySQL 비밀번호                     |
| `DB_HOST`     | MySQL 서버 IP 주소 또는 호스트 이름 |
| `DB_PORT`     | MySQL 서버 포트 (기본값: `3306`)   |
| `DB_NAME`     | 사용할 데이터베이스 이름           |

**예시 (`.env` 파일 또는 환경 변수 설정):**
```bash
export DB_USER="root"
export DB_PASSWORD="your_db_password"
export DB_HOST="your-db-host-ip"
export DB_PORT="3306"
export DB_NAME="your_database_name"
export APP_PORT="11809"
```

## 로컬 개발 환경 설정

1.  **소스 코드 클론**: 프로젝트 저장소를 클론합니다.
    ```bash
    git clone <repository_url>
    # 클론된 저장소 디렉토리로 이동합니다. (예: cd coin-api-server-go)
    ```

2.  **의존성 다운로드**: Go 모듈 의존성을 다운로드합니다.
    ```bash
    go mod tidy
    ```

3.  **환경 변수 설정**: 위 [데이터베이스 설정](#데이터베이스-설정) 섹션의 환경 변수들을 설정합니다.

4.  **애플리케이션 실행**: 애플리케이션을 직접 실행합니다.
    ```bash
    go run ./cmd/main.go
    ```
    애플리케이션은 `APP_PORT` 환경 변수에 설정된 포트(기본값 `11809`)에서 실행됩니다.

## Docker를 이용한 배포

1.  **도커 이미지 빌드**: 프로젝트 루트 디렉토리에서 다음 명령어를 실행하여 도커 이미지를 빌드합니다.
    ```bash
    docker build -t your-dockerhub-username/coin-api-server:latest .
    ```

2.  **도커 이미지 푸시 (선택 사항)**: Docker Hub와 같은 컨테이너 레지스트리에 이미지를 푸시합니다.
    ```bash
    docker push your-dockerhub-username/coin-api-server:latest
    ```

3.  **도커 컨테이너 실행**: 환경 변수를 설정하여 컨테이너를 실행합니다.
    ```bash
    docker run -d \
      --name coin-api-app \
      -p 11809:11809 \
      -e DB_USER="your_db_user" \
      -e DB_PASSWORD="your_db_password" \
      -e DB_HOST="your-db-host-ip" \
      -e DB_PORT="your_db_port" \
      -e DB_NAME="your_database_name" \
      -e APP_PORT="11809" \
      your-dockerhub-username/coin-api-server:latest
    ```
    *   `-e` 옵션의 값들은 실제 데이터베이스 정보로 변경해야 합니다.

4.  **접속 테스트**: `http://<리눅스_호스트_IP>:11809/jetton-product/select` (POST 요청)으로 접속하여 테스트합니다.

## Kubernetes를 이용한 배포

쿠버네티스 배포에 대한 자세한 내용은 `DOC/kubernetes_deployment_guide.md` 파일을 참조하십시오. 다음은 주요 단계입니다.

1.  **`Dockerfile` 확인**: 프로젝트의 `Dockerfile`을 사용하여 도커 이미지를 빌드하고 레지스트리에 푸시합니다.
2.  **`k8s-secret.yaml` 생성**: 데이터베이스 자격 증명을 위한 Secret 파일을 생성하고 Base64 인코딩된 값을 채웁니다.
    ```yaml
    # k8s-secret.yaml 예시
    apiVersion: v1
    kind: Secret
    metadata:
      name: coin-api-db-secret
    type: Opaque
    data:
      DB_USER: "cm9vdA==" # Base64 인코딩된 DB 사용자 이름
      DB_PASSWORD: "eW91cl9kYl9wYXNzd29yZA==" # Base64 인코딩된 DB 비밀번호
    ```
3.  **`k8s-deployment.yaml` 생성**: Deployment와 Service를 정의하는 파일을 생성합니다. Service 타입은 `NodePort` 또는 `LoadBalancer`를 사용할 수 있습니다.
    ```yaml
    # k8s-deployment.yaml 예시 (NodePort 타입)
    apiVersion: apps/v1
    kind: Deployment
    metadata:
      name: coin-api-server-deployment
      labels:
        app: coin-api-server
    spec:
      replicas: 2
      selector:
        matchLabels:
          app: coin-api-server
      template:
        metadata:
          labels:
            app: coin-api-server
        spec:
          containers:
          - name: coin-api-server
            image: your-dockerhub-username/coin-api-server:latest
            ports:
            - containerPort: 11809
            env:
            - name: DB_USER
              valueFrom:
                secretKeyRef:
                  name: coin-api-db-secret
                  key: DB_USER
            - name: DB_PASSWORD
              valueFrom:
                secretKeyRef:
                  name: coin-api-db-secret
                  key: DB_PASSWORD
            - name: DB_HOST
              value: "your-db-host-ip"
            - name: DB_PORT
              value: "3306"
            - name: DB_NAME
              value: "your_database_name"
            - name: APP_PORT
              value: "11809"
    ---
    apiVersion: v1
    kind: Service
    metadata:
      name: coin-api-server-service
      labels:
        app: coin-api-server
    spec:
      selector:
        app: coin-api-server
      ports:
        - protocol: TCP
          port: 11809
          targetPort: 11809
          nodePort: 31809 # 30000-32767 범위
      type: NodePort
    ```
4.  **쿠버네티스 클러스터에 배포**: `kubectl apply -f k8s-secret.yaml` 후 `kubectl apply -f k8s-deployment.yaml` 명령어로 배포합니다.

## API 엔드포인트 예시

모든 API는 `POST` 요청을 사용합니다.

- `/users/sync`
- `/jetton-coin/balance`
- `/jetton-coin/deposit`
- `/jetton-coin/withdraw`
- `/jetton-coin/deposit-history`
- `/jetton-coin/withdraw-history`
- `/wallet/register`
- `/wallet/update`
- `/wallet/check`
- `/wallet/info`
- `/wallet/balance`
- `/wallet/jetton-balance`
- `/wallet/send`
- `/wallet/jetton-send`
- `/gas/balance`
- `/gas/fees`
- `/gas/deposit`
- `/gas/deposit-history`
- `/chips/purchase-with-jetton-coin`
- `/chips/convert-to-jetton-coin`
- `/chips/convert-history`
- `/jetton-product/select`
- `/chip-product/select`

---

**참고**: 이 `README.md` 파일은 프로젝트의 기본적인 정보를 제공합니다. 실제 배포 환경 및 요구사항에 따라 추가적인 설정이나 문서화가 필요할 수 있습니다.

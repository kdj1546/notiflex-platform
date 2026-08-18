# Notiflex Platform 실습 여정

이 문서는 Notiflex Platform을 설계하고 배포하는 실습의 장별 진행 과정과 판단 근거를 기록한다. 각 장에서 무엇을 만들었는지뿐 아니라 검증 결과, 시행착오, 남은 과제를 함께 남기며, 누적된 기록은 추후 9장의 최종 회고 자료로 활용한다.

## 기록 원칙

- 작업을 마칠 때 날짜, 목표, 주요 결정, 검증 근거를 기록한다.
- 성공 여부는 명령 실행이나 실제 환경 확인 결과를 근거로 판단한다.
- 예상과 달랐던 점과 다음 단계에서 개선할 점을 숨기지 않고 남긴다.
- 일시적인 값보다 재현 가능한 설정과 명시적인 버전 정보를 우선 기록한다.
- 토큰, 비밀번호, 인증서 등 민감정보는 기록하지 않는다.

## 2장: 컨테이너 애플리케이션 배포

2장에서는 최소 Go API를 구현하고 scratch 기반 컨테이너 이미지를 만든 뒤, Artifact Registry와 GKE를 연결해 Kubernetes에서 실제 동작하는지 검증했다.

### 2장 진행 상황

| 영역 | 상태 | 검증 근거 |
| --- | --- | --- |
| Go API | 완료 | 단위 테스트와 이미지 빌드 단계에서 `go test ./...` 통과 |
| 컨테이너 이미지 | 완료 | scratch 기반 `notiflex-api:v0.1.0` 이미지 생성 |
| Artifact Registry | 완료 | 서울 리전의 `notiflex` 저장소에서 태그와 digest 확인 |
| Kubernetes 매니페스트 | 완료 | Kustomize dev overlay 렌더링 성공 |
| GKE 배포 | 완료 | Deployment `2/2` Ready, Pod 2개 Running |
| 서비스 내부 연결 | 완료 | Service Endpoint 2개 연결, health/ready 응답 HTTP 200 |
| 외부 트래픽 | 예정 | Service가 ClusterIP이므로 클러스터 외부에는 노출하지 않음 |
| CI/CD | 예정 | GitHub Actions 워크플로 미구성 |

### 2026-08-18: 애플리케이션 기반 구성

#### 목표

외부 프레임워크 없이 Go 표준 라이브러리만으로 실행 가능한 알림 API의 최소 기반을 만든다.

#### 구현 및 결정

- 서비스 정보, liveness, readiness, 알림 접수 엔드포인트를 구현했다.
- 알림 채널은 `email`, `sms`, `webhook`으로 제한하고 입력값을 검증한다.
- JSON 구조화 로그와 graceful shutdown을 적용했다.
- `/healthz`와 `/readyz`를 분리해 Kubernetes probe가 사용할 수 있게 했다.
- 정상 요청과 잘못된 채널에 대한 단위 테스트를 작성했다.

#### 배운 점

초기 단계에서는 프레임워크를 추가하지 않아도 Go 표준 라이브러리만으로 HTTP API, 라우팅, 로깅, 종료 처리를 충분히 구성할 수 있었다. 상태 확인 엔드포인트를 애플리케이션 단계부터 준비하면 이후 컨테이너와 Kubernetes 검증이 단순해진다.

### 2026-08-18: 최소 컨테이너 이미지 구성

#### 목표

런타임 의존성과 공격 표면이 작은 배포 이미지를 만든다.

#### 구현 및 결정

- `golang:1.24.6-alpine3.22` 빌드 스테이지와 `scratch` 최종 스테이지를 사용했다.
- `CGO_ENABLED=0`으로 정적 Linux 바이너리를 생성했다.
- 최종 이미지에서는 UID/GID `65532`의 비루트 사용자로 실행한다.
- 빌드 과정에 포맷 검사와 단위 테스트를 포함했다.
- 버전과 커밋 정보를 빌드 시점에 주입할 수 있도록 구성했다.

#### 검증 결과

- Artifact Registry 이미지: `asia-northeast3-docker.pkg.dev/project-abe17619-8440-4f86-82c/notiflex/notiflex-api:v0.1.0`
- 이미지 digest: `sha256:1cc94acdd8e694ed5f3799d779302f9e27db754848c4569819d4653ca30a2890`
- 이미지 크기: 약 2.54 MB
- 저장소의 immutable tag 설정이 활성화되어 있다.

#### 배운 점

scratch 이미지는 크기가 작고 불필요한 런타임 도구가 없다는 장점이 있다. 반면 셸 기반 디버깅이 불가능하므로 애플리케이션 로그, health endpoint, Kubernetes 관측 수단을 미리 갖추는 것이 중요하다.

### 2026-08-18: Kubernetes 배포 구성 및 검증

#### 목표

GKE에 API 인스턴스 두 개를 배포하고 ClusterIP Service를 통해 클러스터 내부에서 안정적으로 접근한다.

#### 구현 및 결정

- `notiflex` Namespace를 별도 매니페스트로 관리한다.
- `notiflex-api` Deployment의 replica를 2로 설정했다.
- readiness와 liveness probe를 각각 `/readyz`, `/healthz`에 연결했다.
- CPU와 메모리 request/limit를 설정했다.
- 비루트 실행, read-only root filesystem, capability drop, RuntimeDefault seccomp를 적용했다.
- Service는 ClusterIP로 구성하고 서비스 포트 `80`을 컨테이너 포트 `8080`에 연결했다.
- Kustomize dev overlay에서 Artifact Registry의 `v0.1.0` 이미지를 사용한다.

#### 실제 클러스터 검증 결과

- Namespace `notiflex`: `Active`
- Deployment `notiflex-api`: `2/2` Ready, 2 Available
- Pod: 2개 모두 `Running`, restart 0회
- Service: `ClusterIP`, 포트 `80/TCP`
- Endpoint: 두 Pod의 `8080` 포트가 모두 연결됨
- `GET /healthz`: HTTP 200, `{"status":"ok"}`
- `GET /readyz`: HTTP 200, `{"status":"ok"}`

#### 배운 점

매니페스트 렌더링 성공만으로 실제 서비스 동작을 보장할 수 없다. Deployment 가용성, Pod 상태, Service Endpoint 연결, 실제 HTTP 응답까지 순서대로 확인해야 애플리케이션 경로 전체가 동작한다고 판단할 수 있다.

### 2장 완료 시점의 남은 과제와 관찰 항목

- GitHub Actions에서 테스트, 이미지 빌드, Artifact Registry push를 자동화한다.
- Workload Identity Federation을 사용해 장기 서비스 계정 키 없이 CI를 인증한다.
- 외부 공개가 필요하면 Gateway API 또는 Ingress 도입 여부와 TLS 전략을 결정한다.
- Artifact Registry 취약점 스캔 API가 비활성 상태이므로 활성화 여부와 비용을 검토한다.
- 운영 환경 overlay와 환경별 replica, resource, autoscaling 정책을 정의한다.
- 로그, 메트릭, 알림을 구성하고 장애 상황에서의 관측 가능성을 검증한다.
- 실제 알림 전송을 위한 비동기 처리, 재시도, 저장소 설계를 진행한다.

## 향후 9장 회고를 위한 메모

이 절은 9장의 실습 내용이 아니라, 현재 2장에서 얻은 기록을 나중에 회고할 수 있도록 마련한 준비 영역이다. 9장에서는 아래 질문을 기준으로 전체 여정을 되돌아보며, 각 후속 장에서도 관련 근거를 계속 축적한다.

1. 최초 목표와 최종 결과 사이에 어떤 차이가 있었는가?
2. 가장 효과적이었던 기술적 결정과 다시 선택하지 않을 결정은 무엇인가?
3. 수동 작업 중 자동화했어야 할 부분은 무엇인가?
4. 빌드부터 실제 HTTP 응답까지 어떤 검증이 결함을 가장 빨리 발견했는가?
5. 보안, 비용, 신뢰성 사이에서 어떤 트레이드오프를 선택했는가?
6. 문제가 발생했을 때 증상, 원인, 해결책은 각각 무엇이었는가?
7. 다음 프로젝트에서 처음부터 적용할 원칙은 무엇인가?

### 2장 기준 회고용 지표

| 지표 | 현재 기준값 | 9장 비교 항목 |
| --- | --- | --- |
| 컨테이너 이미지 크기 | 약 2.54 MB | 기능 확장 후 크기 변화 |
| 애플리케이션 replica | 2 | 부하 및 가용성 요구 반영 여부 |
| Pod 재시작 횟수 | 최초 검증 시 0회 | 운영 중 안정성 |
| health/ready 응답 | 모두 HTTP 200 | 장애 및 복구 시 동작 |
| 수동 배포 단계 | 존재 | CI/CD 자동화로 제거된 단계 |

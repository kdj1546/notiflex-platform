# notiflex-platform 프로젝트 컨텍스트

## 목적

`notiflex-platform`은 B2B 알림 SaaS 플랫폼의 애플리케이션, Google Cloud 인프라,
Kubernetes 배포 구성 및 운영 자동화를 함께 관리하는 저장소다. 이 프로젝트는
Kubernetes 운영 환경 구축 실습을 목적으로 한다.

## 기술 스택 및 운영 환경

- 애플리케이션 언어: Go
  - Go 표준 라이브러리만 사용한다.
  - 외부 웹 프레임워크와 애플리케이션 프레임워크를 사용하지 않는다.
- 컨테이너: 최소 크기의 `scratch` 베이스 이미지를 사용한다.
- Kubernetes: GKE Standard의 Zonal 클러스터를 사용한다.
- CI/CD: GitHub Actions를 사용하며 Argo CD 도입을 예정한다.
- Kubernetes 네임스페이스: `notiflex`
- Kubernetes 컨텍스트: `gke-sysnet4admin_book_gitaiops`

## Google Cloud 기본값

| 항목 | 값 |
| --- | --- |
| 프로젝트 ID | `project-abe17619-8440-4f86-82c` |
| 프로젝트 표시 이름 | `min-gitaiops-project` |
| 기본 리전 | `asia-northeast3` (서울) |
| 기본 존 | `asia-northeast3-a` |
| Artifact Registry 호스트 | `asia-northeast3-docker.pkg.dev` |
| Artifact Registry 저장소 | 미정 — 생성 전에 이름과 형식을 확인할 것 |

컨테이너 이미지 주소는 다음 형식을 사용한다.

```text
asia-northeast3-docker.pkg.dev/project-abe17619-8440-4f86-82c/<REPOSITORY>/<IMAGE>:<TAG>
```

## 디렉터리 역할

- `apps/`: 서비스와 워커 등 애플리케이션 소스
- `infrastructure/terraform/`: Google Cloud 인프라 코드와 환경별 구성
- `kubernetes/base/`: 공통 Kubernetes 매니페스트
- `kubernetes/overlays/`: 환경별 Kustomize 오버레이
- `docs/architecture/`: 아키텍처 결정과 설계 문서
- `scripts/`: 반복 가능한 개발·배포 자동화
- `.github/workflows/`: CI/CD 워크플로

## 작업 원칙

1. 기본 브랜치는 `main`을 사용한다.
2. 명령을 실행하기 전에 현재 상태를 확인한다. Kubernetes 작업 전에는
   `kubectl --context gke-sysnet4admin_book_gitaiops get` 계열 명령을, Google Cloud 작업 전에는
   `gcloud config list` 등 대상과 설정을 확인할 수 있는 명령을 먼저 실행한다.
3. 파일을 변경하기 전에 기존 내용을 먼저 읽는다.
4. 에러가 발생하면 원인을 분석하고 해결 방안을 제시한 뒤 다음 작업을 진행한다.
5. 클라우드 리소스는 가능하면 Terraform으로 선언하고 수동 변경을 문서화한다.
6. Kubernetes 환경별 차이는 `overlays/`에 두고 공통 설정을 복제하지 않는다.
7. 모든 Kubernetes 매니페스트에 `notiflex` 네임스페이스를 명시한다.
8. 모든 `kubectl` 명령에는 잘못된 클러스터를 대상으로 실행하지 않도록
   `--context gke-sysnet4admin_book_gitaiops`를 반드시 지정한다.
9. 리소스를 생성하거나 삭제하기 전에는 대상과 영향 범위를 먼저 설명한다.
10. 컨테이너 이미지에 `latest` 태그를 사용하지 않고 명시적인 버전 태그를 사용한다.
11. 서울 배포의 기본 리전과 존은 각각 `asia-northeast3`, `asia-northeast3-a`다.
12. 변경 후 관련 포맷터, 정적 검사와 테스트를 실행한다.
13. 신규 외부 리소스를 생성하거나 비용·권한에 영향을 주는 명령은 실행 전에 대상을 확인한다.

## 보안 원칙

- ADC 파일, OAuth 토큰, API 키, 서비스 계정 키, 비밀번호와 인증서를 커밋하지 않는다.
- 로컬 개발은 ADC를 사용하고 CI/CD는 장기 서비스 계정 키 대신 Workload Identity Federation을 우선한다.
- 비밀 값은 Secret Manager 또는 승인된 CI 비밀 저장소에서 주입한다.
- 토큰, 키 및 비밀번호를 코드나 Kubernetes 매니페스트에 하드코딩하지 않는다.
  환경 변수, GitHub Secrets 또는 Secret Manager를 사용해 주입한다.
- 실제 비밀을 예제 파일에 넣지 말고 `<PLACEHOLDER>` 또는 명시적인 더미 값을 사용한다.
- `.gitignore`만 신뢰하지 말고 커밋 전 staged diff에서 민감정보를 확인한다.

## 기본 검증 명령

도구가 설치된 범위에서 변경 영역에 맞는 명령을 실행한다.

```powershell
terraform fmt -check -recursive infrastructure/terraform
kubectl --context gke-sysnet4admin_book_gitaiops kustomize kubernetes/overlays/dev
git diff --check
```

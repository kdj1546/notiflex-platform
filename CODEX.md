# notiflex-platform 프로젝트 컨텍스트

## 목적

`notiflex-platform`은 Notiflex 서비스의 애플리케이션, Google Cloud 인프라,
Kubernetes 배포 구성 및 운영 자동화를 함께 관리하는 저장소다.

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
2. 클라우드 리소스는 가능하면 Terraform으로 선언하고 수동 변경을 문서화한다.
3. Kubernetes 환경별 차이는 `overlays/`에 두고 공통 설정을 복제하지 않는다.
4. 서울 배포의 기본 리전과 존은 각각 `asia-northeast3`, `asia-northeast3-a`다.
5. 변경 후 관련 포맷터, 정적 검사와 테스트를 실행한다.
6. 신규 외부 리소스를 생성하거나 비용·권한에 영향을 주는 명령은 실행 전에 대상을 확인한다.

## 보안 원칙

- ADC 파일, OAuth 토큰, API 키, 서비스 계정 키, 비밀번호와 인증서를 커밋하지 않는다.
- 로컬 개발은 ADC를 사용하고 CI/CD는 장기 서비스 계정 키 대신 Workload Identity Federation을 우선한다.
- 비밀 값은 Secret Manager 또는 승인된 CI 비밀 저장소에서 주입한다.
- 실제 비밀을 예제 파일에 넣지 말고 `<PLACEHOLDER>` 또는 명시적인 더미 값을 사용한다.
- `.gitignore`만 신뢰하지 말고 커밋 전 staged diff에서 민감정보를 확인한다.

## 기본 검증 명령

도구가 설치된 범위에서 변경 영역에 맞는 명령을 실행한다.

```powershell
terraform fmt -check -recursive infrastructure/terraform
kubectl kustomize kubernetes/overlays/dev
git diff --check
```

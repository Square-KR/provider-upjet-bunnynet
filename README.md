# Square-KR Bunny CDN Provider

[Wildbit의 Bunny.net Provider](https://github.com/wildbitca/provider-upjet-bunnynet)를 포크했다. Square-KR은 Family와 CDN 패키지를 Linux AMD64와 ARM64로 빌드한다. 나머지 서비스의 소스는 업스트림 동기화를 위해 유지한다.

## 빌드와 게시

저장소를 서브모듈과 함께 체크아웃한다. `go.mod`의 Go 버전과 Docker Buildx, Crossplane CLI를 설치한다. 두 아키텍처의 컨테이너를 실행할 수 있는 환경에서 다음 명령으로 패키지를 확인한다.

```sh
git submodule update --init --recursive
make vendor vendor.check
make build.square VERSION=v1.1.1-square.1
```

`_output/square`에서 아키텍처별 Family와 CDN 패키지를 확인한다. 로컬 빌드는 레지스트리에 게시하지 않는다.

최초 게시 전에 GitHub의 `production` 환경에 승인 규칙을 설정하고 태그 생성 권한을 확인한다. 환경 이름만 지정하면 승인을 강제할 수 없다.

릴리스 담당자가 검증한 기본 브랜치의 커밋에 `vX.Y.Z-square.N` 태그를 푸시하면 [게시 워크플로](.github/workflows/publish.yml)가 두 패키지를 GHCR에 올린다. 설치 전에 두 패키지의 버전과 공개 범위를 확인한다.

| 패키지 | 관리 대상 |
|---|---|
| `ghcr.io/square-kr/provider-family-bunnynet` | ProviderConfig |
| `ghcr.io/square-kr/provider-bunnynet-cdn` | Pullzone, Hostname, Edgerule, Shield, WafRule, RatelimitRule, AccessList, OptimizerClass |

## 설치

클러스터에 Crossplane을 먼저 설치한다. 게시된 버전으로 다음 예시의 태그를 바꾼다. CDN 패키지의 의존성은 동일한 릴리스의 Family 패키지를 가리킨다.

```yaml
apiVersion: pkg.crossplane.io/v1
kind: Provider
metadata:
  name: provider-bunnynet-cdn
spec:
  package: ghcr.io/square-kr/provider-bunnynet-cdn:v1.1.1-square.1
```

`kubectl get providers.pkg.crossplane.io`에서 두 패키지의 설치와 상태를 확인한다. 네임스페이스 범위의 `ProviderConfig`가 참조할 Secret은 외부 비밀 저장소에서 공급한다. Secret의 `credentials`에는 `api_key` 필드가 있는 JSON 객체가 필요하다.

```yaml
apiVersion: upjet-bunnynet.m.upbound.io/v1beta1
kind: ProviderConfig
metadata:
  name: bunny
  namespace: bunny
spec:
  credentials:
    source: Secret
    secretRef:
      name: bunny-cdn
      namespace: bunny
      key: credentials
```

## 업스트림 동기화

`upstream`을 원본 저장소로 지정한다. 동기화 브랜치에서 업스트림 변경을 병합하고 생성 코드와 CRD 차이를 함께 검토한다. 패키지 경로와 의존성이 Square-KR의 GHCR을 가리키는지 확인한다.

```sh
git fetch upstream --tags
git switch -c sync/upstream origin/main
git merge upstream/main
make reviewable test
```

업스트림의 Apache 2.0 [라이선스](LICENSE)를 유지한다. 이미지에 포함되는 [OpenTofu](https://github.com/opentofu/opentofu)와 [Bunny.net Terraform Provider](https://github.com/BunnyWay/terraform-provider-bunnynet)는 MPL 2.0을 따른다. 해당 릴리스의 [빌드 설정](Makefile)에 지정된 버전 태그에서 각 소스와 라이선스를 확인할 수 있다.

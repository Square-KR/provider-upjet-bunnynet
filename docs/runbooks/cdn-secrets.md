# CDN Secret 참조로 이전

기존 리소스에 평문이 있으면 새 CRD를 적용하기 전에 관리 대상과 Secret을 준비한다. 기존 필드가 제거되므로 같은 버전의 스키마를 바로 교체하면 원본 주소나 규칙 인수를 잃을 수 있다.

| 리소스 | 기존 필드 | 새 필드 |
|---|---|---|
| Pullzone | `origin.url` | `origin.urlSecretRef` |
| Edgerule | `actionParameter2` | `actionParameter2SecretRef` |
| Edgerule | `actions[].parameter2` | `actions[].parameter2SecretRef` |

1. 기존 객체의 외부 식별자와 연결 관계를 확인한다. 기존 컨트롤러의 동기화를 중지하고 복구 가능한 상태를 보관한다. 평문이 포함된 내보내기 파일은 Git에 추가하지 않는다.
2. 외부 비밀 저장소에서 Secret을 공급한다. 두 번째 인수는 리디렉션 코드와 동적 변수도 참조로 바꾼다. 두 번째 인수가 없는 액션은 필드를 생략한다.
3. 새 CRD와 컨트롤러의 호환성을 격리된 환경에서 확인한다. `spec.forProvider`와 `spec.initProvider`에서 표의 필드를 교체한다. 네임스페이스 범위에서는 같은 네임스페이스의 `name`과 `key`를 사용한다. 클러스터 범위에서는 `namespace`도 지정한다.
4. 기존 숫자형 `pullzone`은 계속 사용할 수 있다. 신규 하위 리소스는 `pullzoneRef.name` 또는 `pullzoneSelector`로 연결할 수 있다.
5. 외부 리소스가 교체되지 않는지 확인한다. 이전 상태와 이벤트, 로그에 남은 키는 교체한다. 공급자가 사용하는 Terraform 상태, 연결 Secret과 디버그 로그의 접근을 제한한다.

[네임스페이스 범위 Pullzone](../../examples-generated/namespaced/cdn/v1alpha1/pullzone.yaml)과 [Edgerule](../../examples-generated/namespaced/cdn/v1alpha1/edgerule.yaml) 예시를 참고한다. 예시에 나온 `example-secret`과 `example-key`는 생성기가 넣은 자리표시자다. 두 리소스를 함께 쓸 때는 원본 URL과 리디렉션 상태 코드가 각각 별도의 Secret 키를 참조하도록 바꾼다.

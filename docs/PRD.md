# apidk 제품기획서

## 1. 문제 정의

OpenAPI는 API의 엔드포인트, 파라미터, 응답 형식을 설명하는 데 강하지만, 실제 사용자가 API를 어떻게 조합하고 반복해서 쓰는지는 충분히 설명하지 못한다. 많은 팀은 OpenAPI 문서를 만든 뒤에도 별도의 SDK, CLI, 샘플 코드, 운영 스크립트, 워크플로 문서를 따로 관리한다.

이 분리는 다음 문제를 만든다.

- API 문서는 있지만 실제 호출 방법을 다시 익혀야 한다.
- SDK는 언어별로 생성되지만, CLI나 자동화 워크플로와 연결되지 않는다.
- 코드 생성 결과가 실제 업무 흐름을 담지 못해 사람이 다시 래핑 코드를 작성한다.
- 인증, 페이지네이션, 재시도, 작업 순서 같은 사용 맥락은 OpenAPI 바깥에 흩어진다.

`apidk`는 이 간극을 줄이기 위한 도구다. 핵심 문장은 다음과 같다.

> OpenAPI describes endpoints. apidk describes how people use them.

## 2. 타깃 사용자

- OpenAPI 문서를 기반으로 내부 도구나 SDK를 만들고 싶은 백엔드 개발자
- API를 CLI에서 바로 탐색하고 호출하고 싶은 플랫폼/인프라 엔지니어
- 파트너 API, SaaS API, 사내 API를 반복적으로 호출하는 자동화 스크립트 작성자
- 장기적으로 API 호출을 업무 워크플로로 묶고 싶은 도구 개발자

## 3. 핵심 가치

- OpenAPI 파일을 런타임에서 직접 읽고 바로 사용할 수 있다.
- 같은 코어를 Go 라이브러리와 CLI 양쪽에서 사용할 수 있다.
- 코드 생성기를 먼저 만들기보다, API를 탐색하고 호출하는 공통 런타임을 먼저 만든다.
- OpenAPI의 한계를 인정하고, 이후 `binding config`와 `workflow spec`으로 사용 맥락을 확장한다.

## 4. 제품 범위

`apidk`의 장기 제품 범위는 세 층으로 나뉜다.

1. OpenAPI spec
   - 엔드포인트, 메서드, 파라미터, 응답 형식의 표준 설명
2. Binding config
   - 인증 방식, 기본 서버, 공통 헤더, 파라미터 별칭, 사용자 친화적 operation 이름
3. Workflow spec
   - 여러 API 호출을 연결하는 작업 흐름, 입력/출력 매핑, 반복 실행 규칙

이번 MVP는 첫 번째 층만 구현한다. 두 번째와 세 번째 층은 문서에 방향만 남긴다.

## 5. MVP 범위

MVP는 아주 작은 동작 가능한 런타임과 CLI를 목표로 한다.

- OpenAPI 3.x YAML/JSON 파일 로드
- `paths` 아래 operation 수집
- `operationId`, HTTP method, path, summary 표시
- Go 코드에서 operation 목록 조회
- Go 코드에서 operationId 기반 HTTP 호출
- CLI에서 operation 목록 출력
- CLI에서 operationId와 `key=value` 파라미터로 간단 호출
- 응답 body를 raw bytes/string으로 반환

## 6. 비범위

이번 단계에서는 다음을 만들지 않는다.

- 완성형 SDK code generator
- workflow DSL 전체 구현
- 인증/OAuth 처리
- 페이지네이션 자동 처리
- retry, timeout policy, rate limit
- typed response generation
- request body schema 기반 입력 검증
- 복잡한 parameter style/explode 규칙

## 7. CLI와 라이브러리 dual interface 전략

`apidk`는 CLI와 라이브러리를 별도 제품으로 보지 않는다. CLI는 코어 런타임을 검증하고 보여주는 첫 번째 사용자 인터페이스이며, 라이브러리는 장기 확장을 위한 실제 중심이다.

- CLI는 빠른 탐색과 실험에 적합하다.
- Go 라이브러리는 다른 도구, 서버, 자동화 시스템에 내장하기 좋다.
- 두 인터페이스는 같은 operation 수집과 호출 로직을 공유해야 한다.
- CLI에서 좋아진 UX는 나중에 binding config 설계의 근거가 될 수 있다.

## 8. OpenAPI의 한계와 binding/workflow 필요성

OpenAPI만으로는 API의 모든 사용 맥락을 알 수 없다.

- 어떤 인증 값을 어디에서 가져와야 하는지 알기 어렵다.
- 페이지네이션을 언제 멈춰야 하는지 알기 어렵다.
- 여러 API 호출의 순서와 의존 관계를 표현하기 어렵다.
- 특정 도메인에서 자주 쓰는 입력 별칭이나 기본값은 OpenAPI에 잘 담기지 않는다.
- 사람이 실제로 부르는 작업 이름과 operationId가 다를 수 있다.

따라서 장기적으로 `apidk`는 다음 구조를 지향한다.

```text
OpenAPI spec + binding config + workflow spec
```

OpenAPI는 API의 표준 계약을 담당하고, binding config는 사람이 편하게 쓰기 위한 연결 규칙을 담당하며, workflow spec은 여러 API 호출을 실제 작업 단위로 묶는다.

## 9. 예시 사용 시나리오

### 시나리오 A: API 탐색

개발자는 파트너사가 준 OpenAPI 파일을 받은 뒤 다음 명령으로 사용 가능한 operation을 확인한다.

```sh
apidk inspect --spec partner-api.yaml
```

출력에서 operationId, method, path, summary를 보고 어떤 API를 호출할지 고른다.

### 시나리오 B: CLI에서 바로 호출

간단한 GET API는 CLI에서 바로 호출한다.

```sh
apidk call --spec partner-api.yaml --operation getUser --param userId=42
```

MVP에서는 path/query parameter만 다루고, 응답 body를 그대로 stdout에 출력한다.

### 시나리오 C: Go 도구에 내장

내부 자동화 도구는 `apidk` 코어 라이브러리를 가져와 OpenAPI 파일을 로드하고 operation 목록을 화면에 보여준다.

```go
runtime, err := apidk.Load("partner-api.yaml")
if err != nil {
    return err
}

for _, op := range runtime.Operations() {
    fmt.Println(op.OperationID, op.Method, op.Path)
}
```

### 시나리오 D: 다음 단계의 binding config

나중에는 다음과 같은 binding config를 통해 사용자 친화적 호출을 제공할 수 있다.

```yaml
operations:
  getUser:
    alias: user.show
    defaults:
      locale: ko-KR
```

이 기능은 MVP 범위가 아니지만, CLI 실험을 통해 어떤 설정이 필요한지 검증한다.

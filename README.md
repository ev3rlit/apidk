# apidk

`apidk`는 OpenAPI를 코드 생성 입력물이 아니라 런타임이 해석하는 API 사용 데이터로 보고, 이를 CLI와 코드 레벨 client로 사용할 수 있게 만드는 데이터드리븐 API 툴이다.

핵심 방향은 단순한 코드 생성기가 아니다. OpenAPI를 기반으로 API client, CLI, workflow로 확장 가능한 코어 런타임을 먼저 만들고, API 사용 방식을 데이터로 쌓아갈 수 있게 한다.

> OpenAPI describes endpoints. apidk describes how people use them.

> apidk treats API usage as data.

## 현재 상태

이 저장소는 초기 MVP 단계다. 지금은 OpenAPI 3.x 파일을 읽고, `paths` 아래 operation을 탐색하고, `operationId`로 간단한 HTTP 요청을 실행하는 기능만 제공한다.

장기적으로는 다음 3층 구조를 지향한다.

```text
OpenAPI spec + binding config + workflow spec
```

이번 MVP에서는 `binding config`와 `workflow spec`을 구현하지 않는다.

## 빌드

```sh
go test ./...
go build ./cmd/apidk
```

직접 실행할 때는 다음처럼 `go run`을 사용할 수 있다.

```sh
go run ./cmd/apidk inspect --spec examples/httpbin.yaml
```

## CLI 예시

operation 목록을 확인한다.

```sh
go run ./cmd/apidk inspect --spec examples/httpbin.yaml
```

예상 출력 형식은 다음과 같다.

```text
getAnything  GET  /anything/{anything}  Return request data for any path.
getStatus    GET  /status/{code}        Return the requested status code.
```

operationId와 파라미터를 넘겨 API를 호출한다.

```sh
go run ./cmd/apidk call --spec examples/httpbin.yaml --operation getAnything --param anything=hello
```

`call` 명령은 응답 body를 stdout에 출력한다. 에러는 stderr로 출력하고 non-zero exit code로 종료한다.

## Go 라이브러리 예시

```go
package main

import (
    "context"
    "fmt"
    "log"

    "github.com/ev3rlit/apidk"
)

func main() {
    runtime, err := apidk.Load("examples/httpbin.yaml")
    if err != nil {
        log.Fatal(err)
    }

    for _, op := range runtime.Operations() {
        fmt.Printf("%s %s %s\n", op.OperationID, op.Method, op.Path)
    }

    res, err := runtime.Call(context.Background(), "getAnything", map[string]string{
        "anything": "hello",
    })
    if err != nil {
        log.Fatal(err)
    }

    fmt.Println(string(res.Body))
}
```

## MVP에서 지원하는 것

- OpenAPI 3.x YAML/JSON 파일 로드
- `paths` 아래 HTTP operation 수집
- `operationId`, method, path, summary 노출
- 첫 번째 `servers.url`을 기본 base URL로 사용
- `operationId` 기반 HTTP 호출
- `{name}` 형태의 path parameter 치환
- 남은 `--param key=value` 값을 query parameter로 추가
- 응답 body를 raw bytes로 반환

## 아직 지원하지 않는 것

- SDK code generation
- binding config
- workflow spec
- 인증/OAuth
- request body 구성
- OpenAPI parameter style/explode 전체 규칙
- typed response generation
- pagination, retry, rate limit
- 복잡한 server variable 처리

## Roadmap

- binding config 초안 설계
- CLI operation alias와 기본값 지원
- 인증 설정 주입 방식 설계
- request body 입력 지원
- workflow spec으로 여러 operation 연결
- Go typed client 생성 실험
- 다른 언어 SDK 생성 가능성 검토

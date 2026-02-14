# CodeTracker
## AI 코딩을 위한 자동 버전 관리 시스템

**AI 코드 에디터와 통합되어 모든 AI 작업을 자동으로 추적합니다.**

---

## 주요 기능

### 완전 자동 추적
- Claude Code, OpenCode 등 AI 코드 에디터 지원
- AI 작업 전후 코드 변경 자동 비교
- 수동 명령 불필요 - 그냥 코딩하세요!

### 강력한 분석
- AI 작업 통계 및 리포트
- 프롬프트별 영향 분석
- 파일별 변경 이력
- 팀 협업 지원

---

## 빠른 시작

### 1. 사전 요구사항

- Go 1.21+ (바이너리 빌드 시) 또는 사전 빌드된 바이너리
- CodeTracker 서버 접속 정보

### 2. 바이너리 빌드

```bash
cd codetracker
go build -o codetracker .
```

크로스 컴파일:

```bash
GOOS=darwin  GOARCH=amd64 go build -o codetracker-darwin .
GOOS=windows GOARCH=amd64 go build -o codetracker.exe .
GOOS=linux   GOARCH=amd64 go build -o codetracker-linux .
```

### 3. 프로젝트 설정

1. CodeTracker 웹사이트에서 계정 등록 및 프로젝트 생성
2. 설정 패키지 다운로드 (`.codetracker/` 포함 zip)
3. 프로젝트 루트에 압축 해제

```bash
cd your-project
unzip codetracker-setup.zip
```

### 4. .gitignore 업데이트

```gitignore
.codetracker/credentials.json
.codetracker/cache/
```

---

## 사용법

### CLI 직접 실행

```bash
# AI 프롬프트 전 - pre-prompt 스냅샷 생성
codetracker pre --prompt "fix the auth bug" --session-id "abc123"

# AI 작업 완료 후 - post-prompt 스냅샷 및 인터랙션 기록
codetracker post --session-id "abc123"
```

### stdin JSON 파이프 (훅 시스템 연동)

```bash
echo '{"prompt":"fix bug","session_id":"abc123"}' | codetracker pre
echo '{"session_id":"abc123"}' | codetracker post
```

### Claude Code 훅 연동

`.claude/settings.json`에 훅 설정:

```json
{
  "hooks": {
    "UserPromptSubmit": [
      {
        "type": "command",
        "command": "codetracker pre"
      }
    ],
    "Stop": [
      {
        "type": "command",
        "command": "codetracker post"
      }
    ]
  }
}
```

### OpenCode 플러그인 연동

`.opencode/plugins/codetracker.ts` 파일을 프로젝트 루트에 배치하면 자동으로 로드됩니다.
외부 의존성 없이 Node.js 내장 모듈만 사용하며, `opencode.config.ts` 수정이 필요 없습니다.

```bash
# 설정 패키지에 포함된 플러그인 파일 확인
ls .opencode/plugins/codetracker.ts

# OpenCode 실행 — 플러그인 자동 로드
opencode
```

**훅 매핑:**

| Claude Code 훅 | OpenCode 훅 | 타입 |
|---|---|---|
| `UserPromptSubmit` | `chat.message` | Blocking |
| `Stop` | `event` → `session.idle` | Non-blocking |

**동작 흐름:**

```
사용자 메시지 입력
  → chat.message 훅 실행
    → 파일 스캔, 스냅샷 생성, 서버 전송
  → AI가 코드 수정
  → session.idle 이벤트 발생
    → 변경 감지, 인터랙션 기록, 서버 전송
```

---

## 동작 방식

```
사용자 프롬프트 입력
  → codetracker pre
    → 파일 스캔 및 SHA256 해시 계산
      → 이전 스냅샷과 비교하여 변경 감지
        → 서버에 스냅샷 전송 (POST /api/snapshots)
          → 세션 정보 저장 (.codetracker/cache/current_session.json)

AI가 코드 수정

AI 작업 완료
  → codetracker post
    → 세션 정보 로드
      → 파일 재스캔 및 변경 감지
        → 서버에 인터랙션 기록 (POST /api/interactions)
          → 스냅샷 캐시 업데이트
            → 세션 파일 정리
```

---

## 실제 사용 예시

### 프롬프트 1: "Add login function"

```
[자동 실행] codetracker pre
  Pre-prompt 스냅샷: auth.py (50줄)

[AI 작업]
  auth.py 수정: +30줄

[자동 실행] codetracker post
  Post-prompt 스냅샷: auth.py (80줄)
  Interaction 기록:
    - 변경: 1개 파일
    - 추가: 30줄
    - 시간: 12.5초
```

### 프롬프트 2: "Add tests"

```
[자동 실행] codetracker pre
  Pre-prompt 스냅샷

[AI 작업]
  test_auth.py 생성: +45줄

[자동 실행] codetracker post
  Post-prompt 스냅샷
  Interaction 기록: +45줄, 18초
```

---

## 프로젝트 구조

### 클라이언트 (Go CLI)

```
go.mod          # Go 모듈 정의 (외부 의존성 없음)
main.go         # CLI 진입점, pre/post 서브커맨드
config.go       # 설정 및 인증 정보 로딩
scanner.go      # 파일 스캔, 패턴 매칭, SHA256 해싱
api.go          # 서버 API HTTP 클라이언트
```

### 서버 (Go + PostgreSQL)

```
server/
├── main.go                         # 서버 진입점, 라우터 설정, 그레이스풀 셧다운
├── go.mod                          # 서버 전용 Go 모듈
├── migrations/
│   └── 001_initial_schema.sql      # 데이터베이스 스키마 (6 테이블)
├── models/
│   └── models.go                   # 도메인 모델, 요청/응답 DTO
├── router/
│   └── router.go                   # 경로 파라미터 지원 경량 라우터
├── db/
│   ├── db.go                       # DB 연결, 마이그레이션 실행
│   ├── users.go                    # 사용자 CRUD (등록, 로그인, API 키 조회)
│   ├── projects.go                 # 프로젝트 CRUD
│   ├── snapshots.go                # 스냅샷 + 변경사항 쿼리
│   ├── file_contents.go            # 콘텐츠 주소 기반 파일 저장
│   ├── conversations.go            # 대화 UPSERT
│   └── stats.go                    # 통계 집계 쿼리
├── handlers/
│   ├── helpers.go                  # JSON 응답, 에러 헬퍼
│   ├── health.go                   # GET /api/health
│   ├── auth.go                     # POST /api/auth/register, /api/auth/login
│   ├── projects.go                 # POST /api/projects
│   ├── snapshots.go                # POST /api/snapshots, GET 목록 및 상세
│   ├── interactions.go             # POST /api/interactions
│   ├── conversations.go            # POST /api/conversations
│   ├── files.go                    # GET /api/files/{hash}
│   └── stats.go                    # GET /api/stats/user
├── middleware/
│   ├── auth.go                     # X-API-Key 인증
│   ├── cors.go                     # CORS 헤더
│   ├── logging.go                  # 요청 로깅
│   ├── recovery.go                 # 패닉 복구
│   └── ratelimit.go                # 인메모리 토큰 버킷 속도 제한
└── diff/
    └── diff.go                     # LCS 기반 라인 diff 계산
```

### 설치 후 프로젝트 레이아웃 (클라이언트 측)

```
your-project/
├── .codetracker/           # CodeTracker 데이터
│   ├── config.json         # 설정 (무시 패턴, 추적 확장자 등)
│   ├── credentials.json    # API 키 (git ignore!)
│   └── cache/
│       ├── last_snapshot.json    # 마지막 스냅샷 해시
│       └── current_session.json  # 현재 세션 임시 데이터
│
└── your source files...
```

---

## 설정

### .codetracker/config.json

```json
{
  "version": "3.0",
  "server_url": "http://localhost:5000",
  "ignore_patterns": [
    ".git", "node_modules", "*.pyc", "__pycache__",
    ".codetracker/", ".claude/", ".opencode/",
    "build/", "dist/", "*.exe", "*.log"
  ],
  "track_extensions": [
    ".py", ".js", ".ts", ".go", ".java", ".cpp", ".c",
    ".rs", ".rb", ".php", ".jsx", ".tsx", ".vue",
    ".swift", ".kt", ".md", ".txt"
  ],
  "max_file_size": 1048576,
  "auto_snapshot": {
    "enabled": true,
    "min_interval_seconds": 30,
    "skip_patterns": ["^help", "^what is", "^explain"],
    "only_on_changes": false
  }
}
```

### .codetracker/credentials.json

```json
{
  "api_key": "your-api-key",
  "username": "your-username",
  "email": "your@email.com",
  "current_project_hash": "project-hash"
}
```

---

## 서버 설치 및 실행

### 사전 요구사항

- Go 1.21+
- PostgreSQL 14+ (또는 Docker)

### 1. PostgreSQL 데이터베이스 설정

**옵션 A: Docker 사용 (권장)**

```bash
# PostgreSQL 컨테이너 실행
docker run -d \
  --name codetracker-db \
  -e POSTGRES_USER=codetracker \
  -e POSTGRES_PASSWORD=codetracker \
  -e POSTGRES_DB=codetracker \
  -p 5432:5432 \
  postgres:16-alpine

# 연결 확인
psql "postgres://codetracker:codetracker@localhost:5432/codetracker?sslmode=disable" -c "SELECT 1"
```

**옵션 B: 시스템 PostgreSQL 사용**

```bash
# PostgreSQL 설치 (Ubuntu/Debian)
sudo apt install postgresql postgresql-contrib

# PostgreSQL 설치 (macOS)
brew install postgresql@16

# 사용자 및 데이터베이스 생성
sudo -u postgres psql <<EOF
CREATE USER codetracker WITH PASSWORD 'codetracker';
CREATE DATABASE codetracker OWNER codetracker;
GRANT ALL PRIVILEGES ON DATABASE codetracker TO codetracker;
EOF

# 연결 확인
psql "postgres://codetracker:codetracker@localhost:5432/codetracker?sslmode=disable" -c "SELECT 1"
```

> 테이블 스키마는 서버 시작 시 자동으로 생성됩니다 (`migrations/001_initial_schema.sql`).

### 2. 서버 빌드

```bash
cd server
go build -o codetracker-server .
```

크로스 컴파일:

```bash
GOOS=linux   GOARCH=amd64 go build -o codetracker-server-linux .
GOOS=darwin  GOARCH=arm64 go build -o codetracker-server-darwin .
GOOS=windows GOARCH=amd64 go build -o codetracker-server.exe .
```

### 3. 서버 실행

```bash
# 환경변수 사용
DATABASE_URL="postgres://codetracker:codetracker@localhost:5432/codetracker?sslmode=disable" \
  ./codetracker-server

# 또는 플래그 사용
./codetracker-server \
  --db "postgres://codetracker:codetracker@localhost:5432/codetracker?sslmode=disable" \
  --port 5000
```

| 설정 | 환경변수 | 플래그 | 기본값 |
|---|---|---|---|
| DB 연결 문자열 | `DATABASE_URL` | `--db` | (필수) |
| HTTP 포트 | `PORT` | `--port` | `5000` |

### 4. 서버 동작 확인

```bash
# 헬스체크
curl http://localhost:5000/api/health
# → {"status":"ok"}

# 사용자 등록
curl -X POST http://localhost:5000/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{"username":"testuser","email":"test@example.com","password":"secure123"}'
# → {"user_id":"...","username":"testuser","api_key":"...","created_at":"..."}

# 로그인
curl -X POST http://localhost:5000/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"testuser","password":"secure123"}'
# → {"user_id":"...","api_key":"<YOUR_API_KEY>","projects":[]}

# 프로젝트 생성
curl -X POST http://localhost:5000/api/projects \
  -H "Content-Type: application/json" \
  -H "X-API-Key: <YOUR_API_KEY>" \
  -d '{"name":"my-project","description":"테스트 프로젝트"}'
# → {"project_id":"...","project_hash":"...","name":"my-project","created_at":"..."}

# 사용자 통계
curl http://localhost:5000/api/stats/user \
  -H "X-API-Key: <YOUR_API_KEY>"
```

### 5. 클라이언트 연결 설정

서버에서 발급받은 정보로 `.codetracker/credentials.json`을 구성합니다:

```json
{
  "api_key": "<등록 시 발급받은 API 키>",
  "username": "testuser",
  "email": "test@example.com",
  "current_project_hash": "<프로젝트 생성 시 발급받은 project_hash>"
}
```

`.codetracker/config.json`의 `server_url`이 서버 주소와 일치하는지 확인합니다:

```json
{
  "server_url": "http://localhost:5000"
}
```

### API 엔드포인트 목록

| 메서드 | 경로 | 인증 | 설명 |
|---|---|---|---|
| `GET` | `/api/health` | 불필요 | 서버 상태 확인 |
| `POST` | `/api/auth/register` | 불필요 | 사용자 등록 |
| `POST` | `/api/auth/login` | 불필요 | 로그인 (API 키 반환) |
| `POST` | `/api/projects` | X-API-Key | 프로젝트 생성 |
| `POST` | `/api/snapshots` | X-API-Key | 스냅샷 생성 |
| `GET` | `/api/projects/{hash}/snapshots` | X-API-Key | 스냅샷 목록 조회 |
| `GET` | `/api/snapshots/{id}` | X-API-Key | 스냅샷 상세 조회 |
| `POST` | `/api/interactions` | X-API-Key | AI 인터랙션 기록 |
| `POST` | `/api/conversations` | X-API-Key | 대화 기록 저장 |
| `GET` | `/api/files/{hash}` | X-API-Key | 파일 내용 조회 |
| `GET` | `/api/stats/user` | X-API-Key | 사용자 통계 |

### 데이터베이스 스키마

서버 시작 시 자동 생성되는 6개 테이블:

| 테이블 | 설명 |
|---|---|
| `users` | 사용자 정보 (username, email, password_hash, api_key) |
| `projects` | 프로젝트 정보 (project_hash, name, description) |
| `snapshots` | 코드 스냅샷 (message, parent_snapshot_id, interaction_type) |
| `snapshot_changes` | 파일별 변경 기록 (change_type, lines_added, lines_removed) |
| `file_contents` | 콘텐츠 주소 기반 파일 저장 (해시 기반 중복 제거) |
| `conversations` | AI 대화 기록 (session_id, line_index 기반 UPSERT) |

---

## 보안

### 데이터 보호
- API 키 인증 (X-API-Key 헤더)
- 사용자별 데이터 격리
- 파일 권한 관리 (credentials.json은 chmod 600 권장)

### 에러 처리 철학
- 모든 에러는 stderr로 출력, 항상 exit 0으로 종료
- 네트워크 에러 시 무시 (AI 에디터 작업을 절대 차단하지 않음)
- 설정/인증 파일 누락 시 조용히 종료

---

## 문제 해결

### 스냅샷이 생성되지 않음

1. **인증 정보 확인**
```bash
cat .codetracker/credentials.json
# api_key와 current_project_hash가 있는지 확인
```

2. **서버 연결 확인**
```bash
curl http://localhost:5000/api/health
```

3. **수동 테스트**
```bash
# pre 테스트
codetracker pre --prompt "test" --session-id "test-123"
cat .codetracker/cache/current_session.json

# post 테스트
codetracker post --session-id "test-123"
```

4. **변경 감지 설정 확인**
```json
{
  "auto_snapshot": {
    "only_on_changes": false
  }
}
```

---

## 라이선스

MIT License

---

## 도움이 필요하신가요?

- 문서: `CLAUDE.md`, `INSTALLATION_GUIDE.md`
- 이슈: GitHub Issues
- mail: contact@thinktrace.net

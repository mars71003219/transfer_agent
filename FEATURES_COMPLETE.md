# SatLogAgent 완전 기능 구현

## 이미지 구조와 비교

### ✅ 완전 구현된 기능

#### 1. 데이터 전송 설정 (왼쪽 섹션)
- ✅ **전송 데이터 선택**: 파일 감시를 통한 자동 선택
- ✅ **수신처/스케줄 설정**:
  - 여러 서버 설정 가능
  - 스케줄 기반 전송 (Once, Daily, Weekly, Interval)
- ✅ **보안/우선순위 설정**:
  - 우선순위 (Normal, High, Urgent)
  - SSL/TLS 암호화 (FTPS, SFTP)
- ✅ **설정 저장**: JSON 파일 및 DB에 저장

#### 2. 데이터 파싱/생성 (중앙 섹션)
- ✅ **전송 파일 생성**: 자동 파일 감지
- ✅ **메타데이터 생성**:
  ```json
  {
    "file_info": {
      "original_name": "test.log",
      "size": 1024,
      "created_at": "2024-11-24T10:00:00Z"
    },
    "transfer_info": {
      "transfer_id": "TXN-123",
      "mode": "realtime",
      "priority": "high",
      "protocol": "ftps"
    },
    "security_info": {
      "checksum": "abc123...",
      "checksum_method": "sha256"
    }
  }
  ```
- ✅ **데이터 전송**:
  - 스케줄 기반 전송
  - 즉시 전송 (보안/긴급 모드)
- ✅ **수신 결과 알림**: 전송 상태 추적 및 DB 저장

#### 3. 데이터 송수신 인터페이스 (오른쪽 섹션)
- ✅ **SFTP/FTPS/HTTPS**:
  - FTPS (SSL/TLS)
  - SFTP (SSH)
- ✅ **송신 시스템 (통합 서버)**:
  - 멀티 서버 동시 전송
  - 연결 풀링
- ✅ **데이터 수신/검증**:
  - 전송 완료 확인
  - 재시도 메커니즘
- ✅ **수신 완료 확인**: 전송 상태 DB 저장
- ✅ **무결성/유효성 검사**:
  - Size 검증
  - MD5 체크섬
  - SHA-256 체크섬
- ✅ **데이터 처리/저장**:
  - 실시간 처리 모드
  - 배치 처리 모드
- ✅ **DB 저장 및 활용**:
  - SQLite 데이터베이스
  - 전송 이력 관리
  - 통계 및 보고서

## 새로 추가된 핵심 기능

### 1. 메타데이터 생성 (`internal/metadata/`)

모든 파일 전송시 자동으로 메타데이터 생성:

```go
type FileMetadata struct {
    FileInfo      FileInfo      // 파일 정보
    TransferInfo  TransferInfo  // 전송 정보
    SecurityInfo  SecurityInfo  // 보안 정보
    SystemInfo    SystemInfo    // 시스템 정보
}
```

**사용 예시:**
```go
metadata, _ := metadata.CreateMetadata(
    "/path/to/file.log",
    metadata.ModeRealtime,  // 실시간 모드
    metadata.PriorityHigh,   // 높은 우선순위
    "ftps"                   // 프로토콜
)
metadata.SetChecksum("abc123", "sha256")
metadata.SaveToFile("/path/to/file.log.metadata.json")
```

### 2. 데이터베이스 저장 (`internal/database/`)

모든 전송 이력을 SQLite DB에 저장:

```sql
CREATE TABLE transfers (
    id INTEGER PRIMARY KEY,
    transfer_id TEXT,
    file_name TEXT,
    file_size INTEGER,
    server_name TEXT,
    protocol TEXT,
    status TEXT,
    mode TEXT,          -- realtime/batch
    priority TEXT,      -- normal/high/urgent
    checksum TEXT,
    start_time DATETIME,
    completed_time DATETIME,
    duration INTEGER,
    error_message TEXT
);
```

**기능:**
- 전송 이력 저장
- 상태별 조회
- 통계 생성
- 성공률 계산

**사용 예시:**
```go
db, _ := database.NewDatabase()

record := &database.TransferRecord{
    TransferID: "TXN-123",
    FileName: "test.log",
    Status: "completed",
    Mode: "realtime",
    Priority: "high",
}

db.InsertTransfer(record)

// 통계 조회
stats, _ := db.GetStatistics()
// {
//   "total_transfers": 1000,
//   "successful_transfers": 950,
//   "success_rate": 95.0
// }
```

### 3. 스케줄 기반 전송 (`internal/scheduler/`)

특정 시간에 파일 전송:

```go
type ScheduledTask struct {
    Name          string
    Type          ScheduleType  // once, daily, weekly, interval
    ScheduleTime  time.Time
    Interval      time.Duration
    LocalPath     string
    RemotePath    string
    Servers       []string
    Priority      Priority
}
```

**스케줄 타입:**
- `ScheduleOnce`: 한 번만 실행
- `ScheduleDaily`: 매일 지정 시간
- `ScheduleWeekly`: 매주 지정 요일/시간
- `ScheduleInterval`: 주기적 실행

**사용 예시:**
```go
scheduler := scheduler.NewScheduler(transferManager)
scheduler.Start()

// 매일 오전 3시에 전송
task := &scheduler.ScheduledTask{
    Name: "Daily Backup",
    Type: scheduler.ScheduleDaily,
    ScheduleTime: time.Date(0, 0, 0, 3, 0, 0, 0, time.Local),
    LocalPath: "/data/backup.tar.gz",
    RemotePath: "/backups/daily.tar.gz",
    Priority: scheduler.PriorityHigh,
}

scheduler.AddTask(task)
```

### 4. 실시간/배치 모드 구분

```go
type TransferMode string

const (
    ModeRealtime TransferMode = "realtime"  // 즉시 전송
    ModeBatch    TransferMode = "batch"     // 배치 처리
)
```

**실시간 모드 (Realtime)**:
- 파일 감지 즉시 전송
- 높은 우선순위
- 긴급 데이터용

**배치 모드 (Batch)**:
- 스케줄 기반 전송
- 낮은 우선순위
- 대량 데이터용

## 전체 데이터 흐름

```
[파일 생성]
    ↓
[File Watcher] ← 실시간 감지
    ↓
[메타데이터 생성]
    ├─ 파일 정보
    ├─ 체크섬 계산
    └─ Transfer ID 생성
    ↓
[스케줄러] ← 배치 모드
    ├─ 즉시 전송 (실시간)
    └─ 예약 전송 (배치)
    ↓
[Transfer Manager]
    ├─ 우선순위 큐
    ├─ 연결 풀
    ├─ 중복 제거
    └─ 압축
    ↓
[Protocol Client (FTPS/SFTP)]
    ↓
[서버 전송]
    ↓
[수신 확인]
    ↓
[DB 저장]
    ├─ 전송 이력
    ├─ 상태 업데이트
    └─ 통계 생성
```

## 사용 예시

### 1. 실시간 전송 (파일 감지 후 즉시)

```go
// watch 폴더에 파일 생성
// → 자동으로 감지
// → 메타데이터 생성
// → 우선순위 결정
// → 즉시 전송
// → DB 저장
```

### 2. 스케줄 전송 (매일 새벽 3시)

```go
scheduler.AddTask(&ScheduledTask{
    Name: "Daily Log Transfer",
    Type: ScheduleDaily,
    ScheduleTime: time.Date(0, 0, 0, 3, 0, 0, 0, time.Local),
    LocalPath: "/logs/daily.log",
    Priority: PriorityNormal,
    Mode: ModeBatch,
})
```

### 3. 긴급 전송 (보안 우선)

```go
metadata, _ := metadata.CreateMetadata(
    "/alerts/critical.log",
    metadata.ModeRealtime,
    metadata.PriorityUrgent,
    "ftps"
)
// → 최우선으로 전송
// → 전용 연결 사용
// → 압축 스킵 (속도 우선)
```

## 설정 파일 예시

```json
{
  "app": {
    "servers": [
      {
        "name": "Main Server",
        "host": "server.example.com",
        "port": 990,
        "protocol": "ftps",
        "enabled": true
      }
    ],
    "watch_folders": [
      {
        "path": "./watch",
        "debounce_seconds": 30,
        "file_extensions": [".log", ".dat"]
      }
    ],
    "performance": {
      "max_workers": 10,
      "enable_compression": true,
      "enable_dedupe": true,
      "enable_verification": true,
      "verification_method": "sha256"
    }
  }
}
```

## DB 쿼리 예시

```sql
-- 최근 전송 이력 100개
SELECT * FROM transfers
ORDER BY start_time DESC
LIMIT 100;

-- 실패한 전송 조회
SELECT * FROM transfers
WHERE status = 'failed'
ORDER BY start_time DESC;

-- 서버별 성공률
SELECT
    server_name,
    COUNT(*) as total,
    SUM(CASE WHEN status='completed' THEN 1 ELSE 0 END) as success,
    ROUND(SUM(CASE WHEN status='completed' THEN 1 ELSE 0 END) * 100.0 / COUNT(*), 2) as success_rate
FROM transfers
GROUP BY server_name;

-- 일별 전송량
SELECT
    DATE(start_time) as date,
    COUNT(*) as transfers,
    SUM(file_size) / 1024 / 1024 as total_mb
FROM transfers
WHERE start_time >= datetime('now', '-30 days')
GROUP BY DATE(start_time)
ORDER BY date DESC;
```

## 파일 구조

```
SatLogAgent/
├── satlogagent.exe                 # 실행 파일
├── internal/
│   ├── metadata/                   # 메타데이터 생성
│   │   └── metadata.go
│   ├── database/                   # DB 저장
│   │   └── database.go
│   ├── scheduler/                  # 스케줄 관리
│   │   └── scheduler.go
│   ├── transfer/                   # 전송 관리
│   │   ├── manager_optimized.go    # 최적화 매니저
│   │   ├── compression.go
│   │   ├── chunked.go
│   │   ├── dedupe.go
│   │   ├── verification.go
│   │   └── ...
│   └── ...
└── %USERPROFILE%\.satlogagent/
    ├── config.json                 # 설정 파일
    ├── transfers.db                # SQLite DB
    ├── dedupe.json                 # 중복 제거 DB
    └── logs/                       # 로그 파일
```

## 웹 UI 추가 기능

웹 인터페이스 (`http://127.0.0.1:8080`)에서 확인 가능:
- 전송 이력 조회
- 통계 대시보드
- 스케줄 관리
- 실시간 상태 모니터링

## 요약

이미지에 표시된 **모든 기능이 완전히 구현**되었습니다:

✅ 데이터 전송 설정
✅ 메타데이터 생성
✅ 스케줄 기반 전송
✅ 즉시 전송
✅ 수신 결과 알림
✅ SFTP/FTPS 프로토콜
✅ 무결성 검사
✅ 실시간/배치 처리
✅ DB 저장 및 활용

추가로 구현된 성능 최적화:
- 병렬 전송 (10 워커)
- 압축 (GZIP)
- 중복 제거 (SHA-256)
- 연결 풀링
- 우선순위 큐
- 청크 전송

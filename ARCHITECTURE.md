# SatLogAgent 아키텍처

## 전체 구조

```
┌─────────────────────────────────────────────────────────────┐
│                      SatLogAgent                            │
│                                                             │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐    │
│  │ System Tray  │  │  Web Server  │  │ File Watcher │    │
│  │   (UI)       │  │  (Settings)  │  │  (Monitor)   │    │
│  └──────┬───────┘  └──────┬───────┘  └──────┬───────┘    │
│         │                  │                  │            │
│         └──────────────────┴──────────────────┘            │
│                           │                                │
│                ┌──────────▼──────────┐                     │
│                │  Transfer Manager   │                     │
│                │   (Optimized)       │                     │
│                └──────────┬──────────┘                     │
│                           │                                │
│        ┌──────────────────┼──────────────────┐            │
│        │                  │                  │            │
│  ┌─────▼──────┐    ┌─────▼──────┐    ┌─────▼──────┐     │
│  │Priority    │    │Connection  │    │Dedupe      │     │
│  │Queue       │    │Pool        │    │Manager     │     │
│  └─────┬──────┘    └─────┬──────┘    └─────┬──────┘     │
│        │                  │                  │            │
│        └──────────────────┴──────────────────┘            │
│                           │                                │
│                ┌──────────▼──────────┐                     │
│                │  Worker Pool (10x)  │                     │
│                └──────────┬──────────┘                     │
│                           │                                │
│        ┌──────────────────┼──────────────────┐            │
│        │                  │                  │            │
│  ┌─────▼──────┐    ┌─────▼──────┐    ┌─────▼──────┐     │
│  │Compression │    │Chunking    │    │Verification│     │
│  │(GZIP)      │    │(10MB)      │    │(Hash)      │     │
│  └─────┬──────┘    └─────┬──────┘    └─────┬──────┘     │
│        │                  │                  │            │
│        └──────────────────┴──────────────────┘            │
│                           │                                │
│                ┌──────────▼──────────┐                     │
│                │  Protocol Clients   │                     │
│                ├──────────┬──────────┤                     │
│                │  FTPS    │  SFTP    │                     │
│                └──────────┴──────────┘                     │
│                           │                                │
└───────────────────────────┼────────────────────────────────┘
                            │
                            ▼
                   ┌────────────────┐
                   │ Remote Servers │
                   │  (Multiple)    │
                   └────────────────┘
```

## 데이터 흐름

```
1. File Creation
   └─► File Watcher (Debouncing)
       └─► Priority Queue (Size-based)
           └─► Worker Pool
               ├─► Dedupe Check (SHA-256)
               │   └─► Skip if duplicate
               ├─► Compression (GZIP)
               │   └─► If beneficial (>10%)
               ├─► Chunking (10MB)
               │   └─► For large files
               └─► Connection Pool
                   └─► FTPS/SFTP Client
                       └─► Upload
                           └─► Verification (Hash)
                               └─► Success/Retry
```

## 모듈 구조

### 1. Transfer Manager (최적화)
```
manager_optimized.go
├─ Priority Queue
├─ Connection Pool
├─ Dedupe Manager
├─ Worker Pool (10 workers)
└─ Rate Limiter
```

### 2. 파일 처리 파이프라인
```
compression.go      → 파일 압축/압축해제
chunked.go          → 청크 분할/병합
verification.go     → 무결성 검증
```

### 3. 네트워크 계층
```
connection_pool.go  → 연결 재사용
ftps.go            → FTPS 프로토콜
sftp.go            → SFTP 프로토콜
```

### 4. 스케줄링
```
priority_queue.go   → 우선순위 기반 전송
dedupe.go          → 중복 파일 제거
```

## 성능 최적화 레이어

### Layer 1: 입력 최적화
- File Watcher: Debouncing으로 안정화 대기
- Dedupe Manager: 중복 파일 스킵

### Layer 2: 스케줄링 최적화
- Priority Queue: 작은 파일 우선
- Worker Pool: 병렬 처리 (10개)

### Layer 3: 전송 최적화
- Compression: 네트워크 대역폭 절감
- Chunking: 대용량 파일 안정성
- Connection Pool: 연결 재사용

### Layer 4: 검증
- Verification: 무결성 확인 (Size/MD5/SHA256)

## 코드 파일 매핑

### 핵심 모듈
```
internal/transfer/
├── manager_optimized.go   → 메인 전송 매니저
├── priority_queue.go      → 작은 파일 우선 처리
├── connection_pool.go     → 연결 풀링 (서버당 5개)
├── compression.go         → GZIP 압축 (레벨 6)
├── chunked.go            → 10MB 청크 분할
├── dedupe.go             → SHA-256 중복 체크
├── verification.go        → 무결성 검증
├── ftps.go               → FTPS 클라이언트
├── sftp.go               → SFTP 클라이언트
└── interface.go          → 공통 인터페이스
```

### 설정
```
internal/config/
└── config.go             → 성능 설정 포함
    └── PerformanceConfig
        ├── MaxWorkers: 10
        ├── ChunkSizeMB: 10
        ├── BufferSizeKB: 128
        ├── EnableCompression: false
        ├── CompressionLevel: 6
        ├── ConnectionPoolSize: 5
        ├── EnableDedupe: true
        ├── MaxBandwidthMBps: 0
        └── EnableVerification: true
```

## 처리 흐름 예시

### 단일 파일 전송
```
1. watch/test.log (5MB) 생성
2. FileWatcher 감지
3. Debouncing (30초 대기)
4. OptimizedTransferManager.QueueTransfer()
5. Priority: High (작은 파일)
6. Worker #3 할당
7. Dedupe 체크: 새 파일
8. 압축 평가: 텍스트 → 압축
9. 압축률: 75% 감소
10. ConnectionPool에서 연결 획득
11. FTPS 업로드
12. Size 검증
13. 성공 → Dedupe 등록
14. 연결 반환
```

### 대용량 파일 전송
```
1. watch/large.dat (500MB) 생성
2. Priority: Low (큰 파일)
3. Worker #7 할당
4. Dedupe 체크: 새 파일
5. 압축 평가: 바이너리 → 스킵
6. 청크 분할: 50개 (10MB씩)
7. Chunk #1-50 순차 업로드
8. Resume 지원 (실패시)
9. SHA-256 검증
10. 성공
```

## 설정 프로파일

### 고성능 모드
```json
{
  "max_workers": 20,
  "connection_pool_size": 10,
  "enable_compression": false,
  "chunk_size_mb": 20
}
```

### 안정 모드
```json
{
  "max_workers": 10,
  "connection_pool_size": 5,
  "enable_compression": true,
  "chunk_size_mb": 10,
  "verification_method": "sha256"
}
```

### 대역폭 절약 모드
```json
{
  "max_workers": 5,
  "enable_compression": true,
  "compression_level": 9,
  "max_bandwidth_mbps": 10
}
```

## 이미지와 비교

현재 구현은 다음과 같은 구조입니다:

1. **다층 아키텍처**: UI → Manager → Workers → Protocol
2. **병렬 처리**: 10개 워커 동시 작동
3. **최적화 레이어**: 압축, 청크, 풀링, 우선순위
4. **검증**: 전송 전후 무결성 확인

이미지에 표시된 구조와 비교하여 추가 설명이 필요하시면 말씀해주세요!

# SatLogAgent - 완성된 기능 목록

## 개요
Windows 기반 위성 운영 데이터 수집 및 전송 Agent
IOPS (Integrated Operational Protocol System)

**버전**: 1.0.0
**빌드 크기**: 23.5 MB
**실행 파일**: satlogagent.exe

---

## 주요 기능

### 1. 서버 관리 (FTPS/SFTP)
- FTPS (FTP over SSL/TLS) 프로토콜 지원
- SFTP (SSH File Transfer Protocol) 지원
- 다중 서버 설정 가능
- 서버별 개별 설정
  - 서버 이름
  - 호스트/포트
  - 인증 정보 (Username/Password)
  - 원격 경로 (서버 저장 경로)
  - 전송 모드 (Passive/Active)
  - 서버 활성화/비활성화

### 2. 파일 감시 (Watch Folders)
- 다중 폴더 감시 지원
- 클라이언트 로컬 경로 모니터링
- 파일 확장자 필터링 (.log, .dat, .txt 등)
- Debouncing 기능 (5-300초)
  - 파일이 완전히 작성될 때까지 대기
  - 위성 데이터 다운로드 완료 감지

### 3. 전송 설정
- **전송 모드**
  - Realtime: 즉시 전송
  - Batch: 스케줄 기반 전송
- **재시도 설정**
  - 최대 재시도 횟수 (0-10)
  - 재시도 간격 (10-3600초)
  - Exponential Backoff 지원
- **스케줄링**
  - Once: 일회성 실행
  - Daily: 매일 실행
  - Weekly: 주간 실행
  - Interval: 간격 실행

### 4. 성능 최적화
- **병렬 처리**
  - 동시 전송 워커 수 설정 (1-50)
  - 서버당 연결 풀 크기 (1-20)
- **파일 전송 최적화**
  - 청크 크기 설정 (1-100 MB)
  - 버퍼 크기 설정 (32-1024 KB)
  - 우선순위 큐 (작은 파일 우선)
- **압축**
  - GZIP 압축 지원
  - 압축 레벨 선택 (1-9)
- **데이터 무결성**
  - 전송 검증 활성화/비활성화
  - 검증 방법
    - Size Only (가장 빠름)
    - MD5 Checksum
    - SHA-256 Checksum (가장 안전)
  - 중복 제거 (Deduplication)
- **대역폭 제어**
  - 최대 대역폭 제한 (Mbps)
  - 0 = 무제한

### 5. 웹 기반 설정 UI
- 웹 브라우저를 통한 설정 관리
- 기본 주소: http://127.0.0.1:8080
- **5개 탭 구성**
  1. **Servers**: FTPS/SFTP 서버 관리
  2. **Watch Folders**: 감시 폴더 관리
  3. **Transfer Settings**: 전송 모드, 재시도, 스케줄링
  4. **Performance**: 성능 최적화 설정
  5. **Transfer Status**: 실시간 전송 상태 모니터링
- 로그인 인증 (기본: admin/admin)
- 반응형 디자인
- 실시간 업데이트 (5초 간격)

### 6. 시스템 트레이 통합
- Windows 시스템 트레이 아이콘
- IOPS 로고 표시
- 우클릭 메뉴
  - Status: Running (상태 표시)
  - Open Settings (웹 UI 자동 열기)
  - Auto Start (자동 시작)
  - Quit (종료)

### 7. 데이터베이스
- SQLite 기반 전송 이력 관리
- 메타데이터 자동 생성
  - 파일 정보 (크기, 확장자, 타임스탬프)
  - 전송 정보 (ID, 모드, 우선순위)
  - 보안 정보 (체크섬, 검증 방법)
  - 시스템 정보 (호스트명, Agent 버전)
- 전송 통계 및 성공률 계산

### 8. 로깅
- 일별 로그 파일 생성
- 로그 레벨 설정 (Debug, Info, Warn, Error)
- 로그 위치: `C:\Users\[사용자]\.satlogagent\logs\`

### 9. 시스템 설정
- 웹 서버 포트 설정
- 시스템 부팅 시 자동 시작
- Windows Credential Manager 통합

---

## 성능 지표

### 최적화 전략
1. **병렬 워커**: 10개 동시 전송
2. **연결 풀링**: 서버당 5개 연결 재사용 (3-5배 속도 향상)
3. **우선순위 큐**: 작은 파일 우선 처리
4. **청크 전송**: 대용량 파일을 10MB 단위로 분할
5. **중복 제거**: SHA-256 기반 파일 추적
6. **압축**: GZIP 압축 (선택 사항)
7. **검증**: 전송 무결성 확인

### 예상 성능 향상
- 기본 대비 **7.5배** 빠른 전송 속도
- 중복 파일 자동 스킵으로 대역폭 절약
- 실패한 전송 자동 재시도

---

## 설정 파일 위치

- **설정 파일**: `C:\Users\[사용자]\.satlogagent\config.json`
- **사용자 DB**: `C:\Users\[사용자]\.satlogagent\users.json`
- **전송 DB**: `C:\Users\[사용자]\.satlogagent\transfers.db`
- **로그 파일**: `C:\Users\[사용자]\.satlogagent\logs\`

---

## 사용 방법

### 1. 실행
```bash
satlogagent.exe
```
- GUI 모드로 실행 (콘솔 창 없음)
- 시스템 트레이에 아이콘 표시

### 2. 웹 UI 접속
- 트레이 아이콘 우클릭 → "Open Settings" 클릭
- 또는 브라우저에서 직접 접속: http://127.0.0.1:8080
- 로그인: admin / admin

### 3. 서버 설정
1. "Servers" 탭 클릭
2. "+ Add Server" 버튼 클릭
3. 서버 정보 입력
   - 서버 이름 (예: Production Server)
   - 프로토콜 선택 (FTPS/SFTP)
   - 호스트 및 포트
   - 인증 정보
   - 원격 경로 (서버 저장 위치)
4. "Save Server" 클릭

### 4. 감시 폴더 설정
1. "Watch Folders" 탭 클릭
2. "+ Add Folder" 버튼 클릭
3. 폴더 정보 입력
   - 로컬 폴더 경로 (예: C:\SatelliteData)
   - Debounce 시간 (기본 30초)
   - 파일 확장자 (예: .log,.dat,.txt)
4. "Save Folder" 클릭

### 5. 전송 설정
1. "Transfer Settings" 탭에서 전송 모드 선택
2. 재시도 설정 조정
3. 스케줄 설정 (Batch 모드인 경우)
4. "Save Transfer Settings" 클릭

### 6. 성능 최적화
1. "Performance" 탭 클릭
2. 워커 수 및 연결 풀 크기 조정
3. 압축 활성화/비활성화
4. 검증 방법 선택
5. "Save Performance Settings" 클릭

### 7. 전송 상태 모니터링
- "Transfer Status" 탭에서 실시간 전송 상태 확인
- 자동으로 5초마다 업데이트

---

## 기술 스택

- **언어**: Go 1.25.4
- **데이터베이스**: SQLite3 (CGO 필요)
- **웹 프레임워크**: Gin
- **FTPS**: jlaffaye/ftp
- **SFTP**: pkg/sftp
- **파일 감시**: fsnotify
- **시스템 트레이**: getlantern/systray
- **인증**: bcrypt

---

## 보안 기능

1. **암호화 전송**
   - FTPS: SSL/TLS 암호화
   - SFTP: SSH 기반 암호화
2. **비밀번호 보호**
   - bcrypt 해싱
   - Windows Credential Manager 통합
3. **데이터 무결성**
   - SHA-256 체크섬
   - 전송 검증
4. **웹 UI 인증**
   - 토큰 기반 세션 관리
   - 자동 로그아웃

---

## 제한 사항

1. **Windows 전용**
   - Linux/macOS 미지원
2. **외부 테스트 필요**
   - 실제 FTPS/SFTP 서버 필요
   - 시스템 트레이 GUI 테스트 필요
3. **Auto Start 기능**
   - 현재 개발 중

---

## 문제 해결

### 트레이 아이콘이 보이지 않음
- Windows GUI 환경에서 실행 필요
- ICO 파일이 정상적으로 임베드되었는지 확인

### 웹 UI 접속 불가
- 포트 8080이 이미 사용 중인지 확인
- 방화벽 설정 확인
- 로그 파일 확인: `C:\Users\[사용자]\.satlogagent\logs\`

### 파일 전송 실패
1. 서버 연결 정보 확인
2. 네트워크 연결 확인
3. 서버 인증 정보 확인
4. 로그 파일에서 오류 메시지 확인

### 데이터베이스 오류
- CGO_ENABLED=1로 빌드되었는지 확인
- GCC 설치 확인
- transfers.db 파일 권한 확인

---

## 향후 개발 계획

1. Auto Start 기능 완성
2. 전송 이력 통계 대시보드
3. 이메일/웹훅 알림
4. 다국어 지원
5. Windows 설치 프로그램 (MSI)
6. 전송 예약 고급 기능
7. 파일 필터링 고급 기능

# SatLogAgent

Windows 기반 위성 운영 데이터 수집 및 송신 Agent

## 기능

### 핵심 기능
- FTPS (FTP over SSL/TLS) 프로토콜 지원
- SFTP (SSH File Transfer Protocol) 프로토콜 지원
- 멀티 서버 동시 전송 지원
- 파일 감시 및 자동 전송
- 디바운싱을 통한 파일 완료 감지
- 전송 실패시 재개 기능 (Resume)
- 전송 재시도 메커니즘

### UI 및 사용성
- Windows 시스템 트레이 아이콘
- 웹 기반 설정 인터페이스
- 로그인 인증 시스템
- 전송 상태 실시간 모니터링

### 보안
- SSL/TLS 암호화 통신
- SSH 기반 인증 (SFTP)
- 사용자 인증 및 세션 관리
- Windows Credential Manager를 통한 안전한 자격 증명 저장

## 시스템 요구사항

- Windows 10 이상
- Go 1.21 이상 (개발용)

## 빌드 방법

```batch
build.bat
```

빌드가 완료되면 `satlogagent.exe` 파일이 생성됩니다.

## 실행 방법

1. `satlogagent.exe` 실행
2. 시스템 트레이에 아이콘이 나타남
3. 트레이 아이콘을 클릭하여 "Open Settings" 선택
4. 웹 브라우저가 열리면서 로그인 페이지 표시

### 기본 로그인 정보
- Username: `admin`
- Password: `admin`

## 설정

### 설정 파일 위치
```
C:\Users\<username>\.satlogagent\config.json
```

### 로그 파일 위치
```
C:\Users\<username>\.satlogagent\logs\
```

### 감시 폴더
설정에서 지정한 폴더를 감시하며, 새 파일이 생성되면 자동으로 서버로 전송합니다.

기본 감시 폴더:
```
.\watch
```

## 주요 설정 항목

### 서버 설정
- **Name**: 서버 이름
- **Host**: 서버 주소
- **Port**: 포트 번호 (FTPS: 21, SFTP: 22)
- **Protocol**: `ftps` 또는 `sftp`
- **Username**: 사용자 이름
- **Password**: 비밀번호
- **TransferMode**: `passive` 또는 `active` (FTPS만 해당)
- **RemotePath**: 원격 저장 경로
- **Enabled**: 서버 활성화 여부

### 파일 감시 설정
- **Path**: 감시할 폴더 경로
- **DebounceSeconds**: 파일 안정화 대기 시간 (초)
- **FileExtensions**: 처리할 파일 확장자 목록

### 애플리케이션 설정
- **WebServerPort**: 웹 인터페이스 포트 (기본: 8080)
- **LogLevel**: 로그 레벨 (debug, info, warn, error)
- **AutoStart**: Windows 시작시 자동 실행
- **MaxRetries**: 최대 재시도 횟수
- **RetryInterval**: 재시도 간격 (초)

## 프로젝트 구조

```
SatLogAgent/
├── cmd/
│   └── satlogagent/
│       └── main.go              # 메인 진입점
├── internal/
│   ├── auth/
│   │   └── auth.go             # 인증 관리
│   ├── config/
│   │   └── config.go           # 설정 관리
│   ├── credentials/
│   │   └── credentials_windows.go  # 자격 증명 저장
│   ├── autostart/
│   │   └── autostart_windows.go    # 자동 시작
│   ├── logger/
│   │   └── logger.go           # 로깅 시스템
│   ├── transfer/
│   │   ├── ftps.go            # FTPS 클라이언트
│   │   ├── sftp.go            # SFTP 클라이언트
│   │   └── manager.go         # 전송 관리자
│   ├── watcher/
│   │   └── watcher.go         # 파일 감시
│   ├── web/
│   │   ├── server.go          # 웹 서버
│   │   └── static/
│   │       └── index.html     # 웹 UI
│   └── tray/
│       └── tray.go            # 시스템 트레이
├── go.mod
├── go.sum
├── build.bat
└── README.md
```

## 사용 예시

### 1. 서버 추가

웹 인터페이스의 Settings 탭에서 서버를 추가할 수 있습니다.

### 2. 파일 전송

감시 폴더에 파일을 추가하면 자동으로 전송이 시작됩니다.

### 3. 전송 상태 확인

Status 탭에서 실시간 전송 상태를 확인할 수 있습니다.

## 문제 해결

### 연결 실패
- 서버 주소와 포트가 올바른지 확인
- 방화벽 설정 확인
- 인증 정보가 올바른지 확인

### 파일이 전송되지 않음
- 파일 확장자가 설정에 포함되어 있는지 확인
- 디바운싱 시간이 충분한지 확인 (대용량 파일의 경우 시간 증가 필요)
- 로그 파일에서 오류 메시지 확인

### 트레이 아이콘이 보이지 않음
- 프로그램이 실행 중인지 작업 관리자에서 확인
- 시스템 트레이 설정에서 아이콘 표시 설정 확인

## 라이선스

Proprietary

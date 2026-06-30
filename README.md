# GBF 공략 도구

그랑블루 판타지(Granblue Fantasy) 공략을 위한 프로젝트입니다.  
**행동표(アクション表)** 를 단계별로 따라가며 프리퀘스트를 수행할 수 있습니다.

## 기능

- **프리퀘스트 공략 목록** — 카테고리별 가이드 조회
- **행동표 실행 모드** — 단계별 체크, 다음 단계 이동, 구간별 탭
- **사전 준비 체크리스트** — 전투 전 확인 사항
- **진행 저장** — 브라우저 localStorage에 자동 저장

## 포함된 초기 공략

| 공략 | 난이도 | 설명 |
|------|--------|------|
| 루시제로 프리퀘 | 극한 | 다크 랩처 제로 솔로 — 예조 해제 행동표 |
| 장미봉오리 프리퀘 | 초급 | EX2 잡 해금 입문 |
| 불의 시련 프리퀘 | 초급 | 불 속성 기본 연습 |

## 실행 방법

```bash
docker-compose up -d --build
```

브라우저에서 http://localhost 접속

## API

| Method | Path | 설명 |
|--------|------|------|
| GET | `/api/health` | 헬스체크 |
| GET | `/api/guides?category=free_quest` | 가이드 목록 |
| GET | `/api/guides/{slug}` | 가이드 상세 (페이즈·행동표·준비항목) |

## 프로젝트 구조

```
.
├── backend/          # Go API 서버
├── frontend/         # 정적 웹 UI
├── proxy/            # Nginx (정적 파일 + API 프록시)
├── db/               # DB 비밀번호
└── docker-compose.yaml
```

## 중지

```bash
docker-compose down
```

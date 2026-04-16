# dotx

> Universal config/framework manager for AI coding tools

## 한 줄 요약

AI 코딩 도구(Claude Code, Cursor, Windsurf 등)의 설정/프레임워크를 쉽게 전환하고 조합할 수 있는 CLI 도구

## 문제

- SuperClaude, Oh-my-claudecode 같은 프레임워크들이 많아지고 있음
- 근데 한 번에 여러 개 조합해서 쓰거나, 상황별로 전환하기가 어려움
- 프로젝트마다 `.claude/` 폴더 복사하고 다니는 게 귀찮음
- Claude Code뿐 아니라 Cursor, Windsurf 등 다른 AI 도구도 비슷한 상황

## 기존 솔루션

### Modo (https://github.com/lennacodes/modo)
- 거의 동일한 컨셉
- **문제점:**
  - Swift로 작성 → macOS only
  - git clone + 빌드 필요 → 진입장벽 높음
  - 커뮤니티 프리셋 허브 없음
  - GitHub Stars: 2개 (거의 안 쓰임)

## 차별화 포인트

| | Modo | dotx |
|---|---|---|
| 언어 | Swift | Go |
| 플랫폼 | macOS only | 크로스플랫폼 |
| 설치 | git clone + build | `brew install` |
| 커뮤니티 | ❌ | 프리셋 레지스트리 |
| 지원 도구 | Claude Code만 | Claude Code, Cursor, Windsurf 등 |

## 지원할 AI 코딩 도구

- Claude Code (`.claude/`)
- Cursor (`.cursor/`, `.cursorrules`)
- Windsurf (`.windsurfrules`)
- Cline (`.clinerules`)
- VS Code 설정
- 추후 확장 가능

## 기술 스택

- **언어:** Go
- **CLI 프레임워크:** Cobra
- **빌드/배포:** goreleaser
- **패키지 매니저:** Homebrew (brew tap)
- **설정 포맷:** YAML / JSON

## CLI 설계

```bash
# 기본 명령어
dotx use <framework>              # 프레임워크 적용
dotx use <fw1> <fw2> ...          # 여러 개 조합해서 적용
dotx list                         # 설치된 프레임워크 목록
dotx remove <framework>           # 프레임워크 삭제

# 프레임워크 관리
dotx new <name>                   # 새 프레임워크 생성
dotx new <name> --from .          # 현재 프로젝트에서 생성
dotx edit <name>                  # 프레임워크 수정
dotx show <name>                  # 프레임워크 내용 미리보기

# 커뮤니티 (v2)
dotx search <query>               # 커뮤니티에서 검색
dotx install <name>               # 커뮤니티에서 설치
dotx publish <name>               # 내 프레임워크 공유

# 도구별 적용
dotx use superclaude --to claude  # Claude Code에 적용
dotx use cursor-vim --to cursor   # Cursor에 적용
dotx use my-rules --to windsurf   # Windsurf에 적용

# 기타
dotx init                         # 현재 프로젝트 초기화
dotx backup                       # 현재 설정 백업
dotx restore                      # 백업에서 복원
```

## 저장소 구조

```
~/.dotx/
├── config.yaml              # dotx 글로벌 설정
├── frameworks/              # 설치된 프레임워크들
│   ├── superclaude/
│   │   ├── framework.yaml   # 메타데이터
│   │   ├── claude.md
│   │   ├── settings.json
│   │   └── commands/
│   ├── cursor-vim/
│   │   ├── framework.yaml
│   │   └── .cursorrules
│   └── my-custom/
│       └── ...
└── backups/                 # 백업 저장소
```

## 프레임워크 메타데이터 (framework.yaml)

```yaml
name: superclaude
version: 4.1.0
description: Configuration framework for Claude Code
author: SuperClaude-Org
source: https://github.com/SuperClaude-Org/SuperClaude_Framework

# 지원하는 도구
targets:
  - claude

# 포함 파일
files:
  - claude.md
  - settings.json
  - commands/
  - rules/

# 의존성 (다른 프레임워크)
depends: []

# 태그
tags:
  - productivity
  - development
  - claude-code
```

## 머지 전략

여러 프레임워크 조합 시:

| 파일 타입 | 전략 |
|-----------|------|
| `.md` 파일 | 섹션별로 합침 (헤더 추가) |
| `.json` 설정 | deep merge (배열은 union) |
| 디렉토리 | 복사 (충돌 시 경고) |
| rule 파일 | 순서대로 concat |

## MVP (v0.1.0)

- [x] 이름 결정: `dotx`
- [ ] Go + Cobra 프로젝트 셋업
- [ ] `dotx new` - 프레임워크 생성
- [ ] `dotx list` - 목록 보기
- [ ] `dotx use` - 단일 프레임워크 적용
- [ ] `dotx use <a> <b>` - 여러 프레임워크 조합
- [ ] Claude Code 지원 (`.claude/`)
- [ ] Homebrew 배포

## v0.2.0

- [ ] Cursor 지원
- [ ] Windsurf 지원
- [ ] `dotx backup` / `dotx restore`
- [ ] `dotx new --from .`

## v1.0.0

- [ ] 커뮤니티 레지스트리
- [ ] `dotx search` / `dotx install`
- [ ] `dotx publish`
- [ ] GitHub Actions 연동

## 참고 자료

- [Modo](https://github.com/lennacodes/modo) - 유사 프로젝트 (Swift)
- [SuperClaude](https://github.com/SuperClaude-Org/SuperClaude_Framework)
- [Oh-my-claudecode](https://github.com/anthropics/anthropic-cookbook)
- [Cobra CLI](https://github.com/spf13/cobra)
- [goreleaser](https://goreleaser.com/)

## 메모

- "프리셋"보다 "프레임워크" 또는 "config"가 더 적절한 용어
- npm은 `dot-x`랑 비슷하다고 막힘 → Go + Brew로 전환
- 핵심은 **쉬운 설치 + 커뮤니티 프리셋 허브**

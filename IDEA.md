# dotx

> Universal preset manager for AI coding tools

## 한 줄 요약

Codex, Claude Code, OpenCode 같은 AI 코딩 도구의 프리셋을 안전하게 설치,
전환, 적용하는 CLI 도구.

## 문제

- SuperClaude, oh-my-claudecode 같은 프리셋/프레임워크가 계속 늘어나고 있음
- Codex, Claude Code, OpenCode마다 설정 파일 구조가 달라 재사용이 번거로움
- 프로젝트마다 `AGENTS.md`, `.claude/`, `.codex/`, `.opencode/`를 직접 복사하면 충돌과 롤백이 어려움
- 여러 프리셋을 합치는 기능은 매력적이지만, 초반부터 넣으면 충돌 규칙이 제품을 지배함

## 포지셔닝

dotx는 단순 파일 복사 도구가 아니라 "안전한 프리셋 매니저"가 되어야 한다.

- 쓰기 전에 계획을 보여준다
- 프로젝트 로컬 적용을 기본값으로 둔다
- 쓰기 전에 백업을 만든다
- 같은 프리셋 재적용은 idempotent해야 한다
- 충돌은 조용히 덮어쓰지 않고 사용자에게 보여준다
- merge/layering은 v0.5에서 별도 기능으로 다룬다

## 핵심 용어

- Preset: 에이전트 지침, 설정, 명령, 스킬, 서브에이전트를 묶은 재사용 단위
- Target: `codex`, `claude`, `opencode`, `gemini`, `copilot` 같은 도구별 투영
- Scope: `project` 또는 `global`; v0.1은 project 중심
- Operation: 하나의 계획된 파일 작업
- Backup: 쓰기 전 복구 지점

## 지원 순서

| 버전 | 목표 |
|---|---|
| v0.1 | Codex 프로젝트 프리셋 |
| v0.2 | Claude Code 프리셋 |
| v0.3 | OpenCode 프리셋 |
| v0.4 | Gemini CLI, GitHub Copilot CLI |
| v0.5 | 여러 프리셋 merge/layering, 충돌 해결 UX |
| v1.0 | registry, install/search/publish, 검증된 프리셋 배포 |

## 참고할 프리셋 생태계

- Codex: oh-my-codex, OpenAI skills, awesome-codex-skills
- Claude Code: SuperClaude, oh-my-claudecode, BMAD, Superpowers, Claude skills
- OpenCode: oh-my-openagent, awesome-opencode
- Gemini CLI: `GEMINI.md`, `.gemini/settings.json`, `.gemini/commands/*.toml`, extensions
- GitHub Copilot CLI/agent UX: `AGENTS.md`, `.github/copilot-instructions.md`, custom instructions, agents, skills

## CLI 설계

```bash
dotx init

# 프리셋 관리
dotx new senior-reviewer
dotx list
dotx show senior-reviewer

# 단일 프리셋 적용
dotx use senior-reviewer --to codex --dry-run
dotx use senior-reviewer --to codex
dotx use superclaude --to claude
dotx use oh-my-openagent --to opencode

# 상태와 복구
dotx status
dotx undo

# v0.5+
dotx merge superclaude team-rules --to claude
dotx layers
```

초기 문서는 `dotx new/list/show/use`를 정식 명령으로 다룬다. `preset`
서브커맨드는 필요해지면 alias 또는 advanced namespace로 추가한다.

## 저장소 구조

```txt
~/.dotx/
  config.yaml
  presets/
    senior-reviewer/
      preset.yaml
      instructions/AGENTS.md
      codex/config.toml
      codex/agents/reviewer.toml
      skills/reviewer/SKILL.md
  backups/
```

## 프리셋 스키마

```yaml
name: senior-reviewer
version: 0.3.0
description: Senior review setup for AI coding agents
author: justn
tags:
  - review
  - codex

targets:
  codex:
    project:
      files:
        - src: instructions/AGENTS.md
          dest: AGENTS.md
          strategy: markdown-section
        - src: codex/config.toml
          dest: .codex/config.toml
          strategy: toml-merge
        - src: codex/agents/reviewer.toml
          dest: .codex/agents/reviewer.toml
          strategy: copy-file
        - src: skills/reviewer/
          dest: .agents/skills/reviewer/
          strategy: copy-dir
```

## v0.1 MVP

- [x] Go + Cobra 프로젝트 셋업
- [x] 프리셋 스키마 초안
- [x] Codex target adapter 초안
- [x] 백업/status/undo 기반 모델
- [x] `dotx new` 실제 Codex preset scaffold 생성
- [x] `dotx list/show` 실제 store 연동
- [x] `dotx use` 실제 plan 실행
- [x] `dotx status` 실제 state/detect 출력
- [x] `dotx undo` 최신 backup 복원
- [x] GoReleaser 기반 릴리즈 아티팩트 준비
- [ ] Homebrew tap 배포 준비

## 머지 전략

v0.1-v0.4에서는 단일 프리셋 적용만 안정화한다. 여러 프리셋 조합은 v0.5
기능으로 분리한다.

v0.5에서 다룰 전략:

| 파일 타입 | 전략 |
|---|---|
| Markdown | dotx marker 기반 섹션 교체/정렬 |
| TOML/JSON | tool-specific deep merge |
| 디렉토리 | 소유권 추적 후 copy/skip/conflict |
| commands/agents/skills | 이름 충돌 감지와 namespace 제안 |

## 메모

- 제품 언어는 "프리셋"으로 통일한다. SuperClaude 같은 것은 하나의 에이전트가 아니라 프리셋/프레임워크 번들이다.
- "Codex -> Claude Code -> OpenCode -> Gemini/Copilot -> merge" 순서로 좁게 가는 편이 UX를 망치지 않는다.
- 핵심은 쉬운 설치보다 먼저 안전한 적용과 복구다.

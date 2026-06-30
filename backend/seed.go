package main

import "database/sql"

func seedFreeQuests(db *sql.DB) error {
	guides := []struct {
		slug, title, titleJa, category, desc, diff, unlock, hp, limit, notes string
	}{
		{
			slug: "lucifer-zero-fq", title: "루시제로 프리퀘", titleJa: "ルシゼロフリクエ",
			category: "free_quest", desc: "다크 랩처 제로(루시제로) 솔로 프리퀘스트. 예조(予兆) 해제 순서를 따라 클리어합니다.",
			diff: "극한", unlock: "나르그란데 공역 11~14장 클리어, 배틀 시스템 Ver.2",
			hp: "13.5억", limit: "30분", notes: "엘릭실 사용 불가. 주간 보상 2회(월요일 4시 리셋).",
		},
		{
			slug: "rosebud-fq", title: "장미봉오리 프리퀘", titleJa: "薔薇のつぼみフリクエ",
			category: "free_quest", desc: "EX2 잡 해금을 위한 입문 프리퀘. 속성 상성과 기본 편성을 익히기 좋습니다.",
			diff: "초급", unlock: "메인 스토리 일부 진행 후 해금",
			hp: "-", limit: "-", notes: "잡 해금용 퀘스트로, 행동표보다 편성·속성 확인이 중요합니다.",
		},
		{
			slug: "trial-by-fire-fq", title: "불의 시련 프리퀘", titleJa: "火の試練フリクエ",
			category: "free_quest", desc: "불 속성 캐릭터 육성과 기본 전투 루틴 연습용 프리퀘.",
			diff: "초급", unlock: "발더 섬 도착 후",
			hp: "-", limit: "-", notes: "속성 약점(물) 편성으로 안정 클리어.",
		},
	}

	for _, g := range guides {
		res, err := db.Exec(
			`INSERT INTO guides (slug, title, title_ja, category, description, difficulty, unlock_req, hp_total, time_limit, notes)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			g.slug, g.title, g.titleJa, g.category, g.desc, g.diff, g.unlock, g.hp, g.limit, g.notes,
		)
		if err != nil {
			return err
		}
		id, _ := res.LastInsertId()
		switch g.slug {
		case "lucifer-zero-fq":
			if err := seedLuciferZero(db, id); err != nil {
				return err
			}
		case "rosebud-fq":
			if err := seedRosebud(db, id); err != nil {
				return err
			}
		case "trial-by-fire-fq":
			if err := seedTrialByFire(db, id); err != nil {
				return err
			}
		}
	}
	return nil
}

func seedLuciferZero(db *sql.DB, guideID int64) error {
	prep := []struct{ title, desc string }{
		{"편성 세트 Extra 사용", "프리퀘 전용 편성을 미리 저장해 둡니다."},
		{"노란 사과 우선 처리 습관", "강화 어빌로 해제 시 언데드(3턴)가 걸릴 수 있어 마지막에 처리합니다."},
		{"하이 스탬프 준비", "60%, 20% 특수기 구간에서 턴 진행을 멈추고 동기화합니다."},
		{"채팅 상용구 등록", "「すみません フロント飛びました」「クリアオールお願いします」"},
	}
	for i, p := range prep {
		if _, err := db.Exec(
			`INSERT INTO prep_items (guide_id, title, description, sort_order) VALUES (?, ?, ?, ?)`,
			guideID, p.title, p.desc, i+1,
		); err != nil {
			return err
		}
	}

	phases := []struct {
		name, hpRange, summary string
		steps                  []struct {
			trigger, omen, clear, action, notes string
			critical                              bool
		}
	}{
		{
			name: "개막 ~ 81%", hpRange: "100% ~ 81%",
			summary: "개막 3000만 데미지 필수. 95%~80% 예조 3연속 해제.",
			steps: []struct {
				trigger, omen, clear, action, notes string
				critical                              bool
			}{
				{"배틀 시작", "사과 2개", "색깔별 어빌로 처리", "노란 사과는 마지막에 해제", "사과: 빨강=오의게이지↓, 노랑=명중↓/언데드, 파랑=약체/봉인, 초록=턴 데미지", false},
				{"개막", "지 엔드 (強制敗北)", "3000만 데미지", "1턴에 3000만 이상 딜", "실패 시 전원 전투불능", true},
				{"95%", "액시온", "TA 4회", "통상공격 4회 이상", "", false},
				{"다음 턴", "피크스", "오의 2000만", "오의로 딜", "", false},
				{"다음 턴", "세피로트", "어빌 1500만", "어빌로 딜", "", false},
				{"80% 전", "CT MAX", "약체 7회 or 디스펠 2회", "오의/통상공격으로 CT 처리", "공격 진행 없이 클리어 시 테세라 랜덤 출현 주의", true},
				{"테세라 (랜덤)", "테세라", "150만 이상 히트 7회", "연타로 해제", "가능하면 보지 않도록 CT를 정상 처리", false},
			},
		},
		{
			name: "80% ~ 61%", hpRange: "80% ~ 61%",
			summary: "절대부정(오의4) 또는 영원거절(TA3). 이후 딜 비율에 따라 3연속 예조 루트 분기.",
			steps: []struct {
				trigger, omen, clear, action, notes string
				critical                              bool
			}{
				{"80%", "절대부정 / 영원거절", "오의 4회 or TA 3회", "검 장착에 따라 분기 확인", "오비탈 레조넌스: 절대부정=25히트 미만 시 피뎀 고정+오의게이지↓", true},
				{"예조 1 (오의 루트)", "세피로트", "40히트", "연타", "오의 비중이 높을 때", false},
				{"예조 2 (오의 루트)", "피크스", "어빌 1500만", "어빌 딜", "", false},
				{"예조 3 (오의 루트)", "액시온", "TA 4회", "통상공격", "", false},
				{"예조 1 (통공 루트)", "-", "100만 데미지 10회", "통상공격", "통상공격 비중이 높을 때", false},
				{"예조 2 (통공 루트)", "-", "약체 7회", "약체 어빌", "", false},
				{"예조 3 (통공 루트)", "-", "어빌 1500만", "어빌 딜", "", false},
				{"예조 1 (어빌 루트)", "-", "오의 4회", "오의", "어빌 비중이 높을 때", false},
				{"예조 2 (어빌 루트)", "-", "TA 4회", "통상공격", "", false},
				{"예조 3 (어빌 루트)", "-", "40히트", "연타", "", false},
			},
		},
		{
			name: "60% 특수기", hpRange: "60%",
			summary: "黙示録の喇叭 — 하이스탬프로 동기화 후 디버프 리셋 확인.",
			steps: []struct {
				trigger, omen, clear, action, notes string
				critical                              bool
			}{
				{"60%", "黙示録の喇叭", "턴 진행 금지", "하이 스탬프 → 6개 모일 때까지 대기", "디버프 리셋 확인 후 진행. 가드 권장(토속 제외)", true},
				{"특수기 후", "사과 (마지막)", "색깔별 처리", "노란 사과 마지막 해제", "이후 사과 없음", false},
				{"시련 부여", "十二の試練 1~6", "예조 해제로 순차 클리어", "6개 시련 확인", "약체 리셋됨 — 다시 걸어야 함", true},
			},
		},
		{
			name: "60% ~ 21%", hpRange: "60% ~ 21%",
			summary: "6턴 연속 시련 예조. 순서대로 해제.",
			steps: []struct {
				trigger, omen, clear, action, notes string
				critical                              bool
			}{
				{"55%", "十二の試練・第一節", "오의 5회", "오의 사용", "시련1: 매 턴 강화 3개 소거", false},
				{"다음 턴", "十二の試練・第二節", "공격행동 6회", "공격", "시련2: 공격력↑/약점 추가뎀", false},
				{"다음 턴", "十二の試練・第三節", "3500만 데미지", "딜 집중", "시련3: 매 턴 무속성 데미지", false},
				{"다음 턴", "十二の試練・第四節", "약체 10회", "약체 부여", "시련4: 약체 1턴 단축", false},
				{"다음 턴", "十二の試練・第五節", "FC", "FC 발동", "시련5: 3회 공격 확률↑", false},
				{"다음 턴", "十二の試練・第六節", "60히트", "연타", "시련6: 피데미지 컷", true},
			},
		},
		{
			name: "20% ~ 0%", hpRange: "20% ~ 0%",
			summary: "공통 시련(7~12) + 안티 바실레이아. 8번 시련(방어력↑)이 핵심.",
			steps: []struct {
				trigger, omen, clear, action, notes string
				critical                              bool
			}{
				{"20%", "특수기", "하이스탬프 동기화", "6개 확인 후 7~12 시련 확인", "60%와 동일하게 턴 멈춤", true},
				{"공통 시련", "7~12번 중 속성별 1개", "담당 속성이 해제", "6인 협력 시 속성 분담", "8번(방어력↑/약체내성) 미해제 시 클리어 불가", true},
				{"안티 바실레이아", "랜덤 1개", "오의6 / 어빌12 / 66히트", "해제 불가 시 가드 후 재시도", "못 깰 것 같으면 넘기고 다음 조건 대기", true},
				{"클리어", "-", "딜 마무리", "전멸 후 쇼리 오신지 떼", "프론트 전멸 시 ごめんなさい 스탬프", false},
			},
		},
	}

	return insertPhases(db, guideID, phases)
}

func seedRosebud(db *sql.DB, guideID int64) error {
	prep := []struct{ title, desc string }{
		{"물 속성 편성", "장미봉오리는 불 속성 — 물 캐릭터 중심 편성"},
		{"디버프 클리어 캐릭터", "약체/봉인 해제 어빌 준비"},
	}
	for i, p := range prep {
		if _, err := db.Exec(`INSERT INTO prep_items (guide_id, title, description, sort_order) VALUES (?, ?, ?, ?)`,
			guideID, p.title, p.desc, i+1); err != nil {
			return err
		}
	}
	phases := []struct {
		name, hpRange, summary string
		steps                  []struct {
			trigger, omen, clear, action, notes string
			critical                              bool
		}
	}{
		{
			name: "전투", hpRange: "100% ~ 0%",
			summary: "기본 속성 상성 전투. 오의 타이밍만 확인.",
			steps: []struct {
				trigger, omen, clear, action, notes string
				critical                              bool
			}{
				{"1턴", "-", "버프 후 공격", "물 속성 어빌 → 오의", "디버프 걸리면 즉시 해제", false},
				{"2턴~", "-", "HP 확인", "오의/FC로 마무리", "EX2 잡 해금이 목표", false},
			},
		},
	}
	return insertPhases(db, guideID, phases)
}

func seedTrialByFire(db *sql.DB, guideID int64) error {
	prep := []struct{ title, desc string }{
		{"물 속성 편성", "불 보스 — 물 약점"},
		{"회복 캐릭터 1명", "장기전 대비"},
	}
	for i, p := range prep {
		if _, err := db.Exec(`INSERT INTO prep_items (guide_id, title, description, sort_order) VALUES (?, ?, ?, ?)`,
			guideID, p.title, p.desc, i+1); err != nil {
			return err
		}
	}
	phases := []struct {
		name, hpRange, summary string
		steps                  []struct {
			trigger, omen, clear, action, notes string
			critical                              bool
		}
	}{
		{
			name: "전투", hpRange: "100% ~ 0%",
			summary: "불 속성 프리퀘 기본 루틴.",
			steps: []struct {
				trigger, omen, clear, action, notes string
				critical                              bool
			}{
				{"1턴", "-", "버프", "물 어빌로 약점 딜", "", false},
				{"2턴", "-", "오의", "오의 1~2회로 클리어", "재료 파밍 반복 가능", false},
			},
		},
	}
	return insertPhases(db, guideID, phases)
}

func insertPhases(db *sql.DB, guideID int64, phases []struct {
	name, hpRange, summary string
	steps                  []struct {
		trigger, omen, clear, action, notes string
		critical                              bool
	}
}) error {
	for pi, ph := range phases {
		res, err := db.Exec(
			`INSERT INTO phases (guide_id, name, hp_range, sort_order, summary) VALUES (?, ?, ?, ?, ?)`,
			guideID, ph.name, ph.hpRange, pi+1, ph.summary,
		)
		if err != nil {
			return err
		}
		phaseID, _ := res.LastInsertId()
		for si, st := range ph.steps {
			crit := 0
			if st.critical {
				crit = 1
			}
			if _, err := db.Exec(
				`INSERT INTO action_steps (phase_id, trigger_label, omen_name, clear_condition, player_action, notes, is_critical, sort_order)
				 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
				phaseID, st.trigger, st.omen, st.clear, st.action, st.notes, crit, si+1,
			); err != nil {
				return err
			}
		}
	}
	return nil
}

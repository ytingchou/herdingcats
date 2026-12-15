package core

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// CLI parity for Bot growth: bot memory/soul/feedback, look/briefing, skill.

func (a *app) cmdBotGrowth(sub string, pos []string, flags map[string]string) (handled bool, err error) {
	switch sub {
	case "memory":
		return true, a.cmdBotMemory(pos, flags)
	case "soul":
		if len(pos) < 1 {
			return true, usageErr("bot soul <id> [--set \"<text>\"]")
		}
		bot, err := FindBot(a.store.Home, pos[0])
		if err != nil {
			return true, err
		}
		if flags["set"] != "" {
			if err := writeSoul(bot, flags["set"]); err != nil {
				return true, err
			}
			a.printf("✅ %s 的個性（SOUL）已更新", bot.Name)
			return true, nil
		}
		a.printf("%s", readSoul(bot))
		return true, nil
	case "feedback":
		// bot feedback <bot> <task-id> up|down ["correction"]
		if len(pos) < 3 {
			return true, usageErr("bot feedback <bot> <task-id> up|down [\"哪裡不對\"]")
		}
		bot, err := FindBot(a.store.Home, pos[0])
		if err != nil {
			return true, err
		}
		c, err := a.recordFeedback(bot, pos[1], pos[2], strings.Join(pos[3:], " "))
		if err != nil {
			return true, err
		}
		if c != nil {
			a.printf("🧠 已記成候選記憶（待確認）：%s", c.Fact)
			a.printf("   確認：herdingcats bot memory approve %s", c.ID)
		} else {
			a.printf("👍 謝謝回饋")
		}
		return true, nil
	}
	return false, nil
}

func (a *app) cmdBotMemory(pos []string, flags map[string]string) error {
	if len(pos) < 1 {
		return usageErr("bot memory list <bot>|add <bot> \"<fact>\"|forget <bot> \"<text>\"|undo <bot>|candidates [bot]|approve <id>|reject <id>")
	}
	switch pos[0] {
	case "list":
		if len(pos) < 2 {
			return usageErr("bot memory list <bot>")
		}
		bot, err := FindBot(a.store.Home, pos[1])
		if err != nil {
			return err
		}
		facts := readBotMemories(bot)
		if a.json {
			a.printJSON(map[string]any{"bot": bot.ID, "memories": facts})
			return nil
		}
		a.printf("🧠 %s 記得 %d 件事（檔案：%s）", bot.Name, len(facts), botMemoryPath(bot))
		for i, f := range facts {
			a.printf("  %d. %s", i+1, f)
		}
		if pend := a.pendingCandidates(bot.ID); len(pend) > 0 {
			a.printf("⏳ 待確認記憶 %d 條：herdingcats bot memory candidates %s", len(pend), bot.ID)
		}
		return nil
	case "add":
		if len(pos) < 3 {
			return usageErr("bot memory add <bot> \"<fact>\"")
		}
		bot, err := FindBot(a.store.Home, pos[1])
		if err != nil {
			return err
		}
		sup, err := addBotMemory(bot, strings.Join(pos[2:], " "))
		if err != nil {
			return err
		}
		if sup != "" {
			a.printf("✅ 已更新記憶（取代舊的：%s）", sup)
		} else {
			a.printf("✅ %s 記住了", bot.Name)
		}
		return nil
	case "forget":
		if len(pos) < 3 {
			return usageErr("bot memory forget <bot> \"<text>\"")
		}
		bot, err := FindBot(a.store.Home, pos[1])
		if err != nil {
			return err
		}
		removed, err := removeBotMemory(bot, strings.Join(pos[2:], " "))
		if err != nil {
			return err
		}
		a.printf("🗑️ 已忘記：%s（bot memory undo %s 可還原）", removed, bot.ID)
		return nil
	case "undo":
		if len(pos) < 2 {
			return usageErr("bot memory undo <bot>")
		}
		bot, err := FindBot(a.store.Home, pos[1])
		if err != nil {
			return err
		}
		if err := undoBotMemory(bot); err != nil {
			return err
		}
		a.printf("↩️ %s 的記憶已還原到上一個版本", bot.Name)
		return nil
	case "candidates":
		botID := ""
		if len(pos) > 1 {
			botID = pos[1]
		}
		pend := a.pendingCandidates(botID)
		if a.json {
			a.printJSON(pend)
			return nil
		}
		if len(pend) == 0 {
			a.printf("✅ 沒有待確認的記憶")
			return nil
		}
		for _, c := range pend {
			a.printf("[%s] %s（%s）：%s", c.ID, c.BotID, c.Kind, c.Fact)
			if c.Supersedes != "" {
				a.printf("    ⚠️ 會取代舊記憶：%s", c.Supersedes)
			}
		}
		a.printf("確認：bot memory approve <id>　不要：bot memory reject <id>")
		return nil
	case "approve", "reject":
		if len(pos) < 2 {
			return usageErr("bot memory approve|reject <candidate-id>")
		}
		c, err := a.decideCandidate(pos[1], pos[0], flags["fact"])
		if err != nil {
			return err
		}
		a.printf("✅ %s：%s", map[string]string{"approve": "已記住", "reject": "已略過"}[pos[0]], c.Fact)
		return nil
	case "auto":
		// bot memory auto on|off — auto-save low-risk candidates
		if len(pos) < 2 {
			return usageErr("bot memory auto on|off")
		}
		a.growthSettings().MemoryAutoSave = pos[1] == "on"
		a.store.Save()
		a.printf("🧠 低風險記憶自動儲存：%s", map[bool]string{true: "開", false: "關（預設先問你）"}[a.growthSettings().MemoryAutoSave])
		return nil
	}
	return usageErr("bot memory list|add|forget|undo|candidates|approve|reject|auto")
}

func (a *app) cmdLook(args []string) error {
	pos, flags := parseArgs(args)
	if len(pos) > 0 {
		switch pos[0] {
		case "approve", "dismiss", "snooze":
			if len(pos) < 2 {
				return usageErr("look approve|dismiss|snooze <suggestion-id>")
			}
			s := a.findSuggestion(pos[1])
			if s == nil {
				return fmt.Errorf("找不到建議 %s", pos[1])
			}
			if pos[0] == "approve" {
				bot, err := FindBot(a.store.Home, s.BotID)
				if err != nil {
					return err
				}
				a.decideSuggestion(s.ID, "approve")
				t, err := a.executeTaskOpts(bot, s.Prompt, nil, "", execOptions{
					forceDemo: flags["demo"] == "true", source: "look",
					projectID: s.ProjectID, useCurrentProject: s.ProjectID == "",
				})
				if t != nil {
					s.TaskID = t.ID
					a.store.Save()
					a.printf("[task %s | %s] %s", t.ID, t.Status, t.Result)
				}
				return err
			}
			_, err := a.decideSuggestion(pos[1], pos[0])
			if err == nil {
				a.printf("✅ 已%s：%s", map[string]string{"dismiss": "忽略（同類建議會降低優先）", "snooze": "延後一天"}[pos[0]], s.Title)
			}
			return err
		case "settings":
			g := a.growthSettings()
			if flags["frequency"] != "" {
				g.LookFrequency = flags["frequency"]
			}
			if flags["quiet"] != "" { // e.g. 22-8
				parts := strings.Split(flags["quiet"], "-")
				if len(parts) == 2 {
					g.QuietStart, _ = strconv.Atoi(parts[0])
					g.QuietEnd, _ = strconv.Atoi(parts[1])
					g.QuietSet = true
				}
			}
			a.store.Save()
			a.printf("🔭 巡視頻率：%s，安靜時段：%v（%d-%d 點）", g.LookFrequency, g.QuietSet, g.QuietStart, g.QuietEnd)
			return nil
		}
	}
	suggestions := a.lookAround(time.Now())
	if a.json {
		a.printJSON(suggestions)
		return nil
	}
	a.printf("🌅 今日建議（巡視只看不動，你點頭才做）")
	if len(suggestions) == 0 {
		a.printf("✅ 目前沒發現需要處理的事，Bot 團隊待命。")
		return nil
	}
	for _, s := range suggestions {
		a.printf("\n[%s] %s", s.ID, s.Title)
		a.printf("  為什麼：%s", s.Why)
		if s.Evidence != "" {
			a.printf("  證據：%s", s.Evidence)
		}
		a.printf("  建議交給 %s：%s", s.BotID, truncateRunes(s.Prompt, 90))
	}
	a.printf("\n就這樣做：look approve <id>　忽略：look dismiss <id>　稍後：look snooze <id>")
	return nil
}

func (a *app) cmdSkill(args []string) error {
	if len(args) == 0 {
		return usageErr("skill list|show <id>|teach <task-id>|mine <task-id...> [--topic X] [--bot X] [--days N]|suggest|run <id> [--bot X] [--input k=v]|share <id> [--code]|attach <id> <bot>")
	}
	pos, flags := parseArgs(args[1:])
	switch args[0] {
	case "list":
		if a.json {
			a.printJSON(a.store.State.LearnedSkills)
			return nil
		}
		if len(a.store.State.LearnedSkills) == 0 {
			a.printf("還沒有技能。任務成功後用 skill teach <task-id> 把做法存下來。")
			return nil
		}
		for _, sk := range a.store.State.LearnedSkills {
			a.printf("%-24s v%d 執行 %d 次（成功 %d/失敗 %d）%s", sk.ID, sk.Version, sk.Runs, sk.Success, sk.Failure, sk.Name)
		}
		return nil
	case "show":
		if len(pos) < 1 {
			return usageErr("skill show <id>")
		}
		sk := a.findSkill(pos[0])
		if sk == nil {
			return fmt.Errorf("找不到技能 %s", pos[0])
		}
		if a.json {
			a.printJSON(sk)
			return nil
		}
		a.printf("🎓 %s（%s v%d）", sk.Name, sk.ID, sk.Version)
		a.printf("什麼時候用：%s", sk.WhenToUse)
		a.printf("步驟：\n%s", sk.Steps)
		a.printf("驗證：%s", sk.Verification)
		a.printf("適用 Bot：%s　執行 %d 次（成功 %d/失敗 %d）", strings.Join(sk.BotIDs, ","), sk.Runs, sk.Success, sk.Failure)
		return nil
	case "teach":
		if len(pos) < 1 {
			return usageErr("skill teach <task-id> [--name \"技能名稱\"]")
		}
		t := a.store.FindTask(pos[0])
		if t == nil {
			return fmt.Errorf("找不到任務 %s", pos[0])
		}
		if t.Status != "Completed" {
			return fmt.Errorf("任務 %s 狀態是 %s，只有成功的任務能存成技能", t.ID, t.Status)
		}
		bot, err := FindBot(a.store.Home, t.BotID)
		if err != nil {
			return err
		}
		sk := draftSkillFromTask(bot, t)
		if flags["name"] != "" {
			sk.Name = flags["name"]
		}
		if flags["steps"] != "" {
			sk.Steps = flags["steps"]
		}
		saved, err := a.saveSkill(sk)
		if err != nil {
			return err
		}
		a.printf("🎓 已存成技能：%s（%s）", saved.Name, saved.ID)
		a.printf("   執行：skill run %s　分享：skill share %s --code", saved.ID, saved.ID)
		return nil
	case "mine":
		// 從連續對話萃取：給多個 task id，或用 --topic/--bot/--days 篩時間軸。
		var turns []*Task
		if len(pos) > 0 {
			turns = a.turnsByIDs(pos)
		} else {
			days := 0
			fmt.Sscanf(flags["days"], "%d", &days)
			for _, turn := range a.conversationTimeline(flags["bot"], flags["topic"], days) {
				if t := a.store.FindTask(turn.TaskID); t != nil {
					turns = append(turns, t)
				}
			}
		}
		draft := extractSkillDraft(turns, "mine")
		if draft == nil {
			return fmt.Errorf("沒有選到對話：給 task id，或 --topic 主題 / --bot Bot / --days 天數")
		}
		if flags["name"] != "" {
			draft.Name = flags["name"]
		}
		if similar, score, diff := a.similarSkill(draft); similar != nil {
			a.printf("⚠️ 跟既有技能「%s」很像（相似度 %.0f%%），差異：", similar.Name, score*100)
			for _, d := range diff {
				a.printf("   %s", d)
			}
			if flags["merge"] == "true" {
				saved, err := a.saveSkill(mergeSkillDraft(similar, draft))
				if err != nil {
					return err
				}
				a.printf("🎓 已合併進技能：%s（%s v%d）", saved.Name, saved.ID, saved.Version)
				return nil
			}
			a.printf("   加 --merge 合併，或直接存成新技能。")
		}
		saved, err := a.saveSkill(draft)
		if err != nil {
			return err
		}
		a.printf("🎓 已從 %d 輪對話萃取技能：%s（%s）", len(turns), saved.Name, saved.ID)
		a.printf("   步驟：\n%s", saved.Steps)
		if len(saved.Pitfalls) > 0 {
			a.printf("   陷阱：%s", strings.Join(saved.Pitfalls, "；"))
		}
		return nil
	case "suggest":
		patterns := a.detectSkillPatterns()
		if len(patterns) == 0 {
			a.printf("目前沒有重複到值得存技能的模式（同類需求問滿 3 次會主動建議）。")
			return nil
		}
		for _, pat := range patterns {
			a.printf("💡 %s", pat.Message)
			a.printf("   一鍵萃取：skill mine %s", strings.Join(pat.TaskIDs, " "))
		}
		return nil
	case "run":
		if len(pos) < 1 {
			return usageErr("skill run <id> [--bot X] [--input k=v ...]")
		}
		sk := a.findSkill(pos[0])
		if sk == nil {
			return fmt.Errorf("找不到技能 %s", pos[0])
		}
		inputs := map[string]string{}
		// --input may repeat; parseArgs keeps last, so also scan raw args.
		for i, arg := range args {
			if arg == "--input" && i+1 < len(args) {
				if kv := strings.SplitN(args[i+1], "=", 2); len(kv) == 2 {
					inputs[kv[0]] = kv[1]
				}
			}
		}
		t, err := a.runSkill(sk, flags["bot"], inputs, flags["demo"] == "true")
		if t != nil {
			a.printf("[task %s | %s] %s", t.ID, t.Status, t.Result)
		}
		return err
	case "share":
		if len(pos) < 1 {
			return usageErr("skill share <id> [--code] [--yes]")
		}
		pack, redactions, err := a.buildSharePackOpts(nil, "", flags["author"], false, []string{pos[0]})
		if err != nil {
			return err
		}
		printRedactions(a, redactions)
		if !a.confirmShare(flags["yes"] == "true", "確認分享這個技能？") {
			return fmt.Errorf("已取消。確認去敏清單沒問題後，加上 --yes 再跑一次。")
		}
		if flags["code"] == "true" {
			code, err := pack.code()
			if err != nil {
				return err
			}
			a.printf("%s", code)
			return nil
		}
		out := flags["out"]
		if out == "" {
			out = pack.filename()
		}
		if err := writeFileBytes(out, pack.bytes()); err != nil {
			return err
		}
		a.printf("✅ 已匯出技能分享檔：%s（同事用 bot import 匯入）", out)
		return nil
	case "attach":
		if len(pos) < 2 {
			return usageErr("skill attach <skill-id> <bot-id>")
		}
		sk := a.findSkill(pos[0])
		if sk == nil {
			return fmt.Errorf("找不到技能 %s", pos[0])
		}
		if _, err := FindBot(a.store.Home, pos[1]); err != nil {
			return err
		}
		for _, b := range sk.BotIDs {
			if b == pos[1] {
				a.printf("技能 %s 已經掛在 %s 上了", sk.ID, pos[1])
				return nil
			}
		}
		sk.BotIDs = append(sk.BotIDs, pos[1])
		a.store.Save()
		a.printf("✅ 技能「%s」已掛到 %s", sk.Name, pos[1])
		return nil
	}
	return usageErr("skill list|show|teach|mine|suggest|run|share|attach")
}

func writeFileBytes(path string, data []byte) error { return os.WriteFile(path, data, 0o644) }

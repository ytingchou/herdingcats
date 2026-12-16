# 建立你的第一個 Bot

四種方式，不需寫程式：

## A. 互動精靈

```sh
herdingcats bot create
```
詢問 ID、名稱、角色、描述，都有合理預設。進階設定在產生的
`~/.herdingcats/bots/<id>/` 內的 `bot.yaml`／`SOUL.md`／`AGENTS.md`，隨時可編輯。

## B. 複製既有 Bot

```sh
herdingcats bot clone assistant my-assistant
```

## C. 用一句話描述建立

```sh
herdingcats bot create --from-description "專精 FastAPI 的資深 Python 工程師"
```
v0.1 以本機模板產生定義並顯示預覽；使用前請檢視 SOUL.md。

## D. 匯入分享 Bot / 私有 pack

```sh
herdingcats bot import <file.herdingcats-bot.json|HC-BOT-1:...>  # 先預覽差異
herdingcats gallery import <private-GitLab/Azure-pack>           # 審查後安裝
```

用 `herdingcats bot validate <id|path>` 驗證定義。含憑證字面值的定義會被拒絕，
請用 `env:VAR_NAME` 參照。

```
https://github.com/KweezyCode/srs-lists/releases/download/latest/16-kb.srs
https://cdn.jsdelivr.net/gh/KweezyCode/srs-lists@release/telegram.srs
https://github.com/1andrevich/Re-filter-lists/releases/latest/download/ruleset-domain-refilter_domains.srs
https://github.com/legiz-ru/sb-rule-sets/raw/refs/heads/main/no-russia-hosts.srs
```

# Sing-box Routing Rules

Этот репозиторий автоматически генерирует и обновляет подсети (CIDR) в форматах `TXT` и `SRS` для использования в **sing-box**, **v2ray**, **xray** и других инструментах обхода блокировок. Сборка происходит каждую ночь.

## 🔗 Ссылки для скачивания (Байпас блокировок GitHub)

Поскольку сам `github.com` и `raw.githubusercontent.com` могут быть заблокированы в вашем регионе, вы можете использовать следующие зеркала и прокси для загрузки:

### 1. jsDelivr CDN (⚡ Рекомендуется)
Самый быстрый и надежный CDN. Берет файлы напрямую из ветки `release`.

**16-kb:**
* **SRS:** `https://cdn.jsdelivr.net/gh/KweezyCode/srs-lists@release/16-kb.srs`
* **CIDRs:** `https://cdn.jsdelivr.net/gh/KweezyCode/srs-lists@release/16-kb-cidrs.txt`

**Telegram:**
* **SRS:** `https://cdn.jsdelivr.net/gh/KweezyCode/srs-lists@release/telegram.srs`
* **CIDRs:** `https://cdn.jsdelivr.net/gh/KweezyCode/srs-lists@release/telegram-cidrs.txt`

### 2. GHProxy (Зеркало релизов)
Проксирует официальные релизы (Attachments) GitHub.

**16-kb:**
* **SRS:** `https://gh-proxy.com/https://github.com/KweezyCode/srs-lists/releases/download/latest/16-kb.srs`
* **CIDRs:** `https://gh-proxy.com/https://github.com/KweezyCode/srs-lists/releases/download/latest/16-kb-cidrs.txt`

**Telegram:**
* **SRS:** `https://gh-proxy.com/https://github.com/KweezyCode/srs-lists/releases/download/latest/telegram.srs`
* **CIDRs:** `https://gh-proxy.com/https://github.com/KweezyCode/srs-lists/releases/download/latest/telegram-cidrs.txt`

### 3. FastGit / Модифицированный Raw
Дополнительные запасные варианты, если основные оказались недоступны:

**16-kb:**
* **SRS:** `https://raw.fastgit.org/KweezyCode/srs-lists/release/16-kb.srs`
* **CIDRs:** `https://raw.fastgit.org/KweezyCode/srs-lists/release/16-kb-cidrs.txt`

**Telegram:**
* **SRS:** `https://raw.fastgit.org/KweezyCode/srs-lists/release/telegram.srs`
* **CIDRs:** `https://raw.fastgit.org/KweezyCode/srs-lists/release/telegram-cidrs.txt`

### 4. Официальные ссылки GitHub (В случае работы через VPN)

**16-kb:**
* **Release SRS:** `https://github.com/KweezyCode/srs-lists/releases/download/latest/16-kb.srs`
* **Raw Content:** `https://raw.githubusercontent.com/KweezyCode/srs-lists/release/16-kb.srs`

**Telegram:**
* **Release SRS:** `https://github.com/KweezyCode/srs-lists/releases/download/latest/telegram.srs`
* **Raw Content:** `https://raw.githubusercontent.com/KweezyCode/srs-lists/release/telegram.srs`

## no-russia-hosts с geosite-категориями Throne

В `norussiahosts2/config.json` поле `keys` выбирает категории из актуального
каталога Throne. Базовый `no-russia-hosts` всегда сохраняется; категории
и ваши `domain` / `domain_suffix` добавляются к нему. GeoIP не включается.

```sh
cd norussiahosts2
go run .
```

Результат: `no-russia-hosts-upd.json` и `no-russia-hosts-upd.srs`.
Оба файла публикуются существующим release workflow.
Примеры ключей: `claude`, `geosite-discord`, `geosite-openai`.
Подробнее: [конфигурация генератора](norussiahosts2/README.md).

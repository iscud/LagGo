<div align="center">

<img src="docs/icon.png" alt="LagGo" width="96">

# LagGo

Finds out why your game lags while you play, on Windows 10 and 11

يكشف سبب التقطّع أثناء اللعب، على ويندوز 10 و 11

**[Download / تحميل](https://github.com/iscud/LagGo/releases/latest)**

[English](#english) · [العربية](#العربية)

<img src="docs/demo.gif" alt="A snail walks to the part of the connection that causes the lag" width="800">

<img src="docs/light-ar.png" alt="LagGo in Arabic, light mode" width="49%"> <img src="docs/dark-en.png" alt="LagGo in English, dark mode" width="49%">

<img src="docs/replay.png" alt="A lag replayed second by second" width="49%"> <img src="docs/report.png" alt="A report for the internet provider" width="49%">

<sub>The pictures use sample data. / الصور ببيانات تجريبية.</sub>

</div>

## English

Your PC, the router, the internet provider or the game server? Leave LagGo open while you play. When a lag happens, the snail walks to the cause.

### Features

- **The cause of every lag**, with a replay of what happened second by second
- **Who is using the internet**: names the program that fills your line and warns you while you play
- **Heat**: tells when frames drop because the graphics card is hot, not because of the internet
- **A PDF report for your provider** for the last 7 or 30 days
- **An overlay** with ping, FPS, steadiness, heat and more
- **Tests**: a full check, the nearest regions, and the line under load
- **Play mode**: asks the programs you pick to close and uses the fast power plan, then puts it back
- History for each game and each Roblox server, and a before and after for every change you make
- A snail that grows as you play
- Arabic and English, light and dark mode

### What it sends

There is no account, no ads and no tracking. Your history stays on your PC for 60 days.

| To | What for | Can be turned off |
|---|---|---|
| Router, provider, 1.1.1.1, 8.8.8.8 and the game server | One small check a second | Quit LagGo |
| Discord on your PC | Shows the game, map, ping and FPS on your profile. **On from the start** | Settings |
| Roblox | The name and picture of the experience you are in | No |
| GitHub | Asks if there is a new version | Settings |
| Cloudflare and Amazon | The tests | Only when you start one |

### How it stays safe

- It never reads or changes the memory of a game, and adds nothing to it. The overlay is a separate window.
- It works without administrator rights. Reading frames asks once for permission to join the Windows group *Performance Log Users*. Everything else works without it.
- An update runs only if its SHA-256 matches the one GitHub lists for the release. Installing updates by itself is off until you turn it on.
- The interface runs under a strict content policy and loads nothing from the web.

### What it cannot do

- It cannot see what other devices at home are using.
- Roblox servers do not answer ping, so LagGo watches the data that reaches your game.
- Naming the programs that use the internet needs Windows 11 24H2 or newer.
- A cause marked *most likely* is a strong guess, not proof.

### Download

Get `LagGo-Setup-1.8.1.exe` from the [latest release](https://github.com/iscud/LagGo/releases/latest), or `LagGo.exe` to run it without installing. It needs WebView2, which Windows 11 already has. The files are not digitally signed, so Windows may show a SmartScreen warning. Their SHA-256 is written in the release.

### Build from source

Needs Go, Node.js and NSIS.

```powershell
.\build.ps1
```

### License

Open source under the [MIT License](LICENSE). The Rubik font is under the [SIL Open Font License](src/fonts/OFL.txt). LagGo is not affiliated with Roblox, Discord, Steam or any game.

<div dir="rtl">

## العربية

حاسوبك أم الموجّه أم شركة الإنترنت أم خادم اللعبة؟ اترك LagGo مفتوحاً أثناء اللعب، وعندما يحدث تقطّع يمشي الحلزون إلى السبب.

### المميزات

- **سبب كل تقطّع**، مع إعادة ما حدث ثانية بثانية
- **من يستهلك الإنترنت**: يسمّي البرنامج الذي يملأ خطك وينبهك أثناء اللعب
- **الحرارة**: يخبرك إن انخفضت الإطارات بسبب سخونة كرت الشاشة لا بسبب الإنترنت
- **تقرير PDF لشركة الإنترنت** عن آخر 7 أيام أو 30 يوماً
- **شريط فوق اللعبة** فيه زمن الاستجابة والإطارات والثبات والحرارة وغيرها
- **فحوصات**: فحص شامل، وأقرب المناطق، والخط تحت الضغط
- **وضع اللعب**: يطلب من البرامج التي تختارها أن تُغلق ويشغّل خطة الطاقة السريعة، ثم يعيدها كما كانت
- سجل لكل لعبة ولكل خادم في Roblox، ومقارنة قبل كل تغيير تجريه وبعده
- حلزون يكبر كلما لعبت
- عربي وإنجليزي، ووضع فاتح وداكن

### ما الذي يرسله؟

لا حساب ولا إعلانات ولا تتبّع. يبقى سجلك على حاسوبك 60 يوماً.

| إلى | لماذا | هل يمكن إيقافه؟ |
|---|---|---|
| الموجّه وشركة الإنترنت و 1.1.1.1 و 8.8.8.8 وخادم اللعبة | فحص صغير كل ثانية | بإنهاء LagGo |
| Discord على حاسوبك | يعرض اللعبة والخريطة وزمن الاستجابة والإطارات في ملفك. **مفعّل من البداية** | من الإعدادات |
| Roblox | اسم التجربة التي تلعبها وصورتها | لا |
| GitHub | السؤال عن نسخة جديدة | من الإعدادات |
| Cloudflare وAmazon | الفحوصات | لا يحدث إلا عند تشغيلها |

### كيف يحافظ على أمانك؟

- لا يقرأ ذاكرة اللعبة ولا يغيّرها ولا يضيف إليها شيئاً. الشريط نافذة منفصلة.
- يعمل دون صلاحيات المسؤول. قراءة الإطارات تطلب الإذن مرة واحدة للانضمام إلى مجموعة Performance Log Users في ويندوز، وكل ما عداها يعمل دونه.
- لا يُشغَّل أي تحديث إلا إذا طابقت بصمته SHA-256 البصمة المسجلة في GitHub. التثبيت التلقائي متوقف حتى تفعّله.
- تعمل الواجهة بسياسة محتوى صارمة ولا تحمّل شيئاً من الإنترنت.

### ما الذي لا يستطيعه؟

- لا يرى ما تستهلكه الأجهزة الأخرى في المنزل.
- لا تجيب خوادم Roblox عن فحص ping، لذلك يراقب البيانات الواصلة إلى لعبتك.
- تسمية البرامج التي تستهلك الإنترنت تحتاج إلى Windows 11 24H2 أو أحدث.
- السبب المكتوب معه «الأرجح» تخمين قوي وليس دليلاً قاطعاً.

### التحميل

حمّل `LagGo-Setup-1.8.1.exe` من [آخر إصدار](https://github.com/iscud/LagGo/releases/latest)، أو `LagGo.exe` لتشغيله دون تثبيت. يحتاج إلى WebView2 الموجود أصلاً في ويندوز 11. الملفات غير موقّعة رقمياً، لذلك قد يعرض ويندوز تحذير SmartScreen. بصمات SHA-256 مكتوبة في صفحة الإصدار.

### الرخصة

مفتوح المصدر برخصة [MIT](LICENSE). لا علاقة لـ LagGo بشركات Roblox أو Discord أو Steam أو أي لعبة.

</div>

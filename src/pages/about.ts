import { api, type Boot, type Device } from '../services/api'
import { errorText, full, lang, t } from '../services/i18n'
import { intro } from '../components/intro'
import { toast } from '../components/overlay'
import { model } from '../components/snail'
import { updateRow } from '../components/update'
import { h, icon, iconButton, type Icon } from '../utils/dom'
import licences from '../licenses.txt?raw'

const say = (e: unknown) => toast(errorText(e), undefined, true)
const maker = 'iscud'
const ltr = (s: string) => `\u2066${s}\u2069`

const news: { version: string; ar: string[]; en: string[] }[] = [
  { version: '1.8.1', ar: ['حماية أقوى عند طلب إذن قراءة الإطارات وعند تنزيل التحديثات.'], en: ['Stronger protection when asking to read frames and when downloading updates.'] },
  { version: '1.8.0', ar: ['تقرير PDF لشركة الإنترنت عن آخر 7 أيام أو 30 يوماً.', 'اسم البرنامج الذي يستهلك الإنترنت، وتنبيه به أثناء اللعب.', 'حرارة كرت الشاشة، ومعرفة إن كانت سبب انخفاض الإطارات.'], en: ['A PDF report for your provider, for the last 7 or 30 days.', 'The name of the program using up your internet, with a notice while you play.', 'The heat of your graphics card, and whether it made the frames drop.'] },
  { version: '1.7.0', ar: ['أصوات هادئة للمقدمة والأزرار والمفاتيح، ولها مستوى تختاره في الإعدادات.'], en: ['Soft sounds for the intro, the buttons and the switches, with a loudness you choose in the settings.'] },
  { version: '1.6.0', ar: ['مقدمة قصيرة عند فتح البرنامج، ويمكن إيقافها من الإعدادات.', 'صفحة «حول» وفيها معلومات حاسوبك والحقوق والاختصارات.', 'ينبهك البرنامج بعد كل تحديث إلى الجديد فيه.', 'تحسين العرض في النوافذ الصغيرة.'], en: ['A short intro when LagGo opens. You can turn it off in the settings.', 'An About page with your PC details, the rights and the shortcuts.', 'After an update, LagGo tells you what changed.', 'Small windows are laid out better.'] },
  { version: '1.5.1', ar: ['يظهر نشاط LagGo في Discord حتى إن كان برنامج آخر مثل Medal يعرض نشاطه.'], en: ['LagGo shows on Discord even when another program, such as Medal, shows its own status.'] },
  { version: '1.5.0', ar: ['ثبات البيانات: عدد الحزم الواصلة إلى لعبتك وأطول توقف بينها.', 'قياس زمن الاستجابة من اتصال اللعبة نفسها حين لا يجيب خادمها.'], en: ['Data steadiness: how many packets reach your game and the longest pause.', 'Ping read from the game’s own connection when its server does not answer.'] },
  { version: '1.4.0', ar: ['وضع اللعب، وسجل التغييرات، ومقارنة الخوادم، وبطاقة الأسبوع.', 'مستويات الحلزون وقبعاته.', 'إعادة عرض التقطّع ثانية بثانية.', 'التنبيه إلى النسخ الجديدة وتثبيتها.'], en: ['Play mode, the log of changes, server comparison and the week card.', 'Snail levels and hats.', 'A second by second replay of each lag.', 'News of new versions, and installing them.'] },
]

function parts(d: Device): [Icon, string, string[]][] {
  const gb = (n: number) => ltr(`${full(n)} GB`), rows: [Icon, string, string[]][] = [
    ['window', t('abWindows'), [ltr(d.windows), d.build && ltr(d.build)]],
    ['chip', t('abCPU'), [ltr(d.cpu), d.cores ? t('abCores', d.cores, d.threads) : '']],
    ...d.cards.map((c): [Icon, string, string[]] => ['card', t('abGPU'), [ltr(c.name + (c.gb ? ` · ${c.gb} GB` : '')), c.driver && t('abDriver', ltr(c.driver))]]),
    ['memory', t('abMemory'), [ltr([`${d.memory} GB`, d.memoryKind, d.memorySpeed ? `${d.memorySpeed} MT/s` : ''].filter(Boolean).join(' · ')), d.sticks === 1 ? t('abStick') : d.sticks ? t('abSticks', d.sticks) : '']],
    ['pc', t('abScreen'), [...d.screens].sort((a, b) => Number(b.main) - Number(a.main)).map((s) => ltr(`${s.width} × ${s.height} · ${s.hz} Hz`) + (s.main && d.screens.length > 1 ? ` (${t('abMain')})` : ''))],
    ['board', t('abBoard'), [ltr(d.board)]],
    ['disk', t('abDisk'), [t('abFree', gb(d.diskFree), gb(d.disk))]],
    ['net', t('abLink'), [d.link ? t(d.link === 'cable' ? 'abCable' : d.link === 'wifi' ? 'abWifi' : 'abOther') + (d.link !== 'vpn' && d.mbps ? ` · ${ltr(`${full(d.mbps)} Mbps`)}` : '') : t('abNone')]],
  ]
  return rows.map(([a, b, list]): [Icon, string, string[]] => [a, b, list.filter((s) => s && s !== ltr(''))]).filter((r) => r[2].length)
}

function showLicences() {
  const list = licences.split('\n\f\n').map((part) => {
    const cut = part.indexOf('\n'), [name, kind] = part.slice(0, cut).split('\t')
    return h('details', { name: 'licence' }, h('summary', {}, h('b', {}, name), h('small', {}, kind)), h('pre', {}, part.slice(cut + 1)))
  })
  const box = h('dialog', { class: 'dialog licence-box', onclose: () => setTimeout(() => box.remove(), 300), onclick: (e: Event) => { if (e.target === box) box.close() } },
    h('div', { class: 'page-head' }, h('h2', {}, t('abLicence')), h('span', { class: 'spacer' }), iconButton('close', t('close'), () => box.close())), h('div', { class: 'licence-list' }, ...list))
  document.body.append(box)
  box.showModal()
}

export function aboutPage(boot: Boot): HTMLElement {
  const s = boot.settings, pet = h('button', { type: 'button', class: 'about-pet', 'aria-label': 'LagGo', onclick: () => pet.animate([{ transform: 'none' }, { transform: 'scale(1.12, .84)', offset: .18 }, { transform: 'translateY(-34px) scale(.94, 1.08)', offset: .48 }, { transform: 'scale(1.08, .9)', offset: .8 }, { transform: 'none' }], { duration: 620, easing: 'ease-out' }) }, model(s.shell, s.hat))
  const specs = h('div', { class: 'specs' }, h('small', {}, t('abReading'))), copy = h('button', { type: 'button', class: 'btn', disabled: true }, icon('copy'), t('abCopy'))
  void api.device().then((d) => {
    const rows = parts(d)
    specs.replaceChildren(...rows.map(([id, name, [first, ...rest]]) => h('div', { class: 'spec' }, icon(id), h('dl', {}, h('dt', {}, name), h('dd', {}, first, ...rest.map((x) => h('small', {}, x)))))))
    copy.disabled = false
    copy.onclick = () => void window.runtime.ClipboardSetText([`LagGo ${boot.version}`, ...rows.map(([, name, list]) => `${name}: ${list.filter((x) => x !== t('abStick')).join(' · ')}`)].join('\r\n').replace(/[\u2066-\u2069]/g, '')).then((ok) => { if (!ok) throw new Error('failed'); toast(t('abCopied')) }).catch(say)
  }).catch(say)
  const part = (title: string, extra: Node[], ...children: Node[]) => h('section', { class: 'about-part' }, h('div', { class: 'page-head' }, h('h2', {}, title), h('span', { class: 'spacer' }), ...extra), ...children)
  const row = (title: string, text: string, side?: Node) => h('div', { class: 'setting' }, h('span', {}, title, h('small', {}, text)), side)
  const keys = (last: string) => h('span', { class: 'keys' }, h('kbd', {}, 'Ctrl'), ' + ', h('kbd', {}, 'Shift'), ' + ', h('kbd', {}, last))
  const button = (label: string, run: () => void, kind = '') => h('button', { type: 'button', class: `btn ${kind}`, onclick: run }, label)
  const list = h('div', { class: 'news' }, ...news.map((n, i) => h('details', { open: i === 0 }, h('summary', {}, icon('next'), h('bdi', {}, n.version), n.version === boot.version ? h('small', {}, t('abNow')) : null), h('ul', {}, ...n[lang].map((x) => h('li', {}, x))))))
  return h('div', { class: 'about' },
    h('section', { class: 'about-top' }, pet, h('div', { class: 'about-text' }, h('h2', {}, 'LagGo'), h('p', {}, t('abTag')), h('small', {}, t('abMade', maker), ' · ', t('abRights', maker)),
      h('div', { class: 'about-acts' }, button(t('abIntro'), () => void intro(), 'primary'), button(t('abNews'), () => list.scrollIntoView({ behavior: 'smooth', block: 'center' }))))),
    part(t('abPC'), [copy], specs, h('small', {}, t('abPCHint'))),
    part(t('abNews'), [], updateRow(boot.version), list),
    part(t('abKeys'), [], h('div', {}, row(t('abKeyLag'), s.hotkey ? t('hotkeyHint') : t('abKeyOff'), keys('F9')), row(t('abKeyOverlay'), s.hotkey ? '' : t('abKeyOff'), keys('F10')))),
    part(t('abPrivacy'), [], h('div', {}, row(t('privacy'), t('privacyText')), row(t('limits'), t('limitsText')), row(t('abData'), t('abDataText'), button(t('abOpen'), () => void api.openData().catch(say))))),
    part(t('abLegal'), [], h('div', {}, row(t('abOwn'), t('abOwnText', maker)), row(t('abLicence'), t('abLicenceText'), button(t('abRead'), showLicences)), row(t('abMarks'), t('abMarksText')))))
}

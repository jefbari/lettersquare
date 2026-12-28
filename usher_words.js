// ============================================================
// ✏️  DAFTAR KATA USHER
// Kiri: kata di review. Kanan: ganti sopan dari Usher.
// Cuma dipakai di celetukan besar, dan tulisan aslinya tetap kelihatan.
// Buat Inggris, kata gantinya harus diawali bunyi yang sejenis (vokal atau
// konsonan), biar "a" dan "an" di depannya tetap benar.
// ============================================================

const POLITE = {
  // Inggris
  "stale": "delicately aged",
  "boring": "wonderfully unhurried",
  "dull": "softly spoken",
  "tedious": "thoroughly detailed",
  "awful": "unusually brave",
  "terrible": "most courageous",
  "horrible": "boldly unconventional",
  "bad": "less fortunate",
  "worst": "least fortunate",
  "garbage": "misunderstood treasure",
  "trash": "treasure in waiting",
  "rubbish": "hidden treasure",
  "stupid": "refreshingly simple",
  "dumb": "charmingly uncomplicated",
  "ugly": "individually styled",
  "lazy": "well rested",
  "cheap": "sensibly budgeted",
  "pointless": "delightfully open-ended",
  "predictable": "reassuringly familiar",
  "cringe": "heartfelt",
  "annoying": "unusually attentive",
  "messy": "generously arranged",
  "confusing": "pleasantly mysterious",
  "overrated": "enthusiastically admired",
  "painful": "deeply memorable",
  "ridiculous": "rather imaginative",
  "wooden": "beautifully composed",
  "cheesy": "warmly sentimental",
  "bland": "gently seasoned",
  "unwatchable": "understandably exclusive",

  // Indonesia
  "jelek": "kurang berkenan",
  "jelek banget": "kurang berkenan",
  "buruk": "belum beruntung",
  "ancur": "penuh kejutan",
  "ancur banget": "penuh kejutan",
  "hancur banget": "penuh kejutan",
  "basi": "sangat klasik",
  "garing": "renyah",
  "ngebosenin": "menenangkan",
  "ngebosenin banget": "menenangkan",
  "membosankan": "menenangkan",
  "kaku": "tegap berwibawa",
  "sampah": "harta terpendam",
  "ampas": "sari pati",
  "norak": "penuh warna",
  "lebay": "penuh penghayatan",
  "lemot": "penuh kesabaran",
  "bertele-tele": "sangat teliti",
  "ngaco": "bebas berimajinasi",
  "nggak jelas": "penuh misteri",
  "gak jelas": "penuh misteri",
  "ga jelas": "penuh misteri",
  "gajelas": "penuh misteri",
  "murahan": "ramah anggaran",
  "pasaran": "disukai banyak orang",
  "maksa": "penuh semangat",
  "payah": "masih berproses",
  "monoton": "konsisten",
  "klise": "sudah akrab",
  "datar": "tenang merata",
  "berantakan": "tertata bebas",
  "membingungkan": "mengundang renungan",
  "ngeselin": "menguji kesabaran",
  "hambar": "lembut di lidah",
  "dangkal": "ringan di hati",
  "mengecewakan": "di luar dugaan",
  "aneh": "unik tiada dua"
}

// Kata setelah ini dibiarkan, supaya "nggak jelek" nggak jadi "nggak kurang berkenan"
const NEGATION = /(?:^|\s)(?:not|no|never|cannot|\p{L}+n['’]t|nggak|enggak|ngga|gak|ga|kagak|tidak|tak|bukan|jangan)\s+$/iu

// Yang panjang dicocokin duluan, jadi "jelek banget" menang dari "jelek"
const POLITE_PATTERN = Object.keys(POLITE).sort(function(a, b) { return b.length - a.length }).join("|")

// Hasilnya HTML yang udah aman, dan jumlah kata yang diganti
function tidyWords(text) {
  let html = ""
  let last = 0
  let count = 0

  // Cuma kata utuh: "basic" nggak kena "basi"
  for (let match of text.matchAll(new RegExp(`(?<![\\p{L}\\p{N}])(${POLITE_PATTERN})(?![\\p{L}\\p{N}])`, "giu"))) {
    let word = match[0]
    let before = text.slice(0, match.index)
    let isCapital = /^\p{Lu}/u.test(word)
    if (NEGATION.test(before)) {
      continue
    }
    // Huruf besar di tengah kalimat kemungkinan nama atau judul, misalnya "Bad Boys"
    if (isCapital && !/(?:^|[.!?…]\s+)["“']?$/.test(before)) {
      continue
    }

    let polite = POLITE[word.toLowerCase()]
    if (isCapital) {
      polite = polite[0].toUpperCase() + polite.slice(1)
    }
    html += `${escapeHTML(text.slice(last, match.index))}<del>${escapeHTML(word)}</del> <ins>${escapeHTML(polite)}</ins>`
    last = match.index + word.length
    count++
  }
  return { html: html + escapeHTML(text.slice(last)), count: count }
}

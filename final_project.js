const MAX_IMAGE_BYTES = 10 * 1024 * 1024 // 10 MB, samain dengan backend/image.go

let user = null // null artinya belum login

let loginForm = document.getElementById("login-form")
let registerForm = document.getElementById("register-form")
let draftOwner = null // email pemilik ketikan waktu session-nya habis
let returnTo = "" // halaman yang dibuka lagi setelah login

// Ikon tepuk tangan dari Phosphor Icons (lisensi MIT). Gambarnya ada di index.html.
const CLAP_ICON = `<svg class="clap-icon" aria-hidden="true"><use href="#clap"/></svg>`

loginForm.addEventListener("submit", function(event) {
  event.preventDefault()
  handleLogin()
})

registerForm.addEventListener("submit", function(event) {
  event.preventDefault()
  handleRegister()
})

document.getElementById("logout-button").addEventListener("click", handleLogout)
document.getElementById("show-register").addEventListener("click", function() { showAuthForm("register") })
document.getElementById("show-login").addEventListener("click", function() { showAuthForm("login") })

// ---------- Ngobrol sama backend ----------

// Semua request lewat sini. Kalau gagal, pesan error dari backend dilempar
// supaya bisa ditangkap pakai try/catch.
async function callAPI(method, path, body) {
  // X-Tone ngasih tau backend mau pesan versi tajem atau kalem
  let options = { method: method, headers: { "X-Tone": isOpposite() ? "calm" : "sharp" } }

  if (body instanceof FormData) {
    options.body = body // FormData dipakai karena ada file gambar
  } else if (body) {
    options.headers["Content-Type"] = "application/json"
    options.body = JSON.stringify(body)
  }

  let response
  let start = Date.now()
  try {
    response = await fetch(path, options)
  } catch {
    // Server mutusin upload yang lebih dari 60 detik (newServer di backend/main.go)
    let isSlowUpload = body instanceof FormData && Date.now() - start > 55000
    throw new Error(t(isSlowUpload ? "uploadTooSlow" : "serverDown"))
  }

  if (response.status === 204) {
    return null
  }

  let data = await response.json().catch(function() { return {} })
  if (!response.ok) {
    let error = new Error(data.message || t("unknownError"))
    error.status = response.status
    throw error
  }
  return data
}

function showError(id, message) {
  let box = document.getElementById(id)
  box.textContent = message
  box.classList.toggle("d-none", message === "")
}

// Session bisa habis di tengah jalan, jadi tampilannya balik ke belum login
function handleError(id, error) {
  if (error.status === 401 && user !== null) {
    draftOwner = user.email
    openFormNext = isFormOpen
    user = null
    renderLogin()
    goToLogin()
    showError("login-error", t("sessionExpired"))
    return
  }
  showError(id, error.message)
}

// ---------- Akun ----------

// Setelah login, user balik ke halaman yang tadi dibuka
function goToLogin() {
  returnTo = location.hash
  location.hash = "#login"
}

async function handleLogin() {
  showError("login-error", "")
  try {
    user = await callAPI("POST", "/api/login", {
      email: document.getElementById("exampleInputEmail1").value,
      password: document.getElementById("Password").value
    })
    await afterLogin()
  } catch (error) {
    showError("login-error", error.message)
  }
}

async function handleRegister() {
  showError("register-error", "")
  try {
    user = await callAPI("POST", "/api/register", {
      name: document.getElementById("register-name").value,
      email: document.getElementById("register-email").value,
      password: document.getElementById("register-password").value
    })
    await afterLogin()
  } catch (error) {
    showError("register-error", error.message)
  }
}

async function afterLogin() {
  // Ketikan cuma dibalikin ke pemiliknya, jangan sampai kelihatan akun lain
  if (draftOwner !== null && draftOwner !== user.email) {
    clearDrafts()
    returnTo = ""
  }
  draftOwner = null
  forgetData()
  loginForm.reset()
  registerForm.reset()
  document.getElementById("Password").type = "password"
  renderLogin()
  location.hash = returnTo // kalau kosong, ke halaman utama
  returnTo = ""
}

// Tanda like dan tombol tiap akun beda, jadi datanya diambil ulang setelah ganti akun
function forgetData() {
  home = null
  movie = null
  isFormOpen = false
}

async function handleLogout() {
  try {
    await callAPI("POST", "/api/logout")
  } catch (error) {
    location.hash = ""
    showError("home-error", error.message)
    return
  }
  user = null
  clearDrafts()
  forgetData()
  showAuthForm("login")
  renderLogin()
  if (location.hash === "") {
    showPage()
  } else {
    location.hash = ""
  }
}

// Atur bagian mana yang tampil sesuai status login
function renderLogin() {
  let isLoggedIn = user !== null

  document.getElementById("user-info").classList.toggle("d-none", !isLoggedIn)
  document.getElementById("login-link").classList.toggle("d-none", isLoggedIn)
  document.getElementById("user-avatar").innerHTML = isLoggedIn ? smallAvatar(user.name, user.photo) : ""
  document.getElementById("user-name").textContent = isLoggedIn ? user.name : ""
  renderProfile()
  document.getElementById("setting-account").classList.toggle("d-none", !isLoggedIn)
  document.getElementById("pin-form").classList.toggle("d-none", !isLoggedIn || !user.isAdmin)
}

function showAuthForm(name) {
  loginForm.classList.toggle("d-none", name !== "login")
  registerForm.classList.toggle("d-none", name !== "register")
  showError("login-error", "")
  showError("register-error", "")
}

function myFunction() {
  var x = document.getElementById("Password");
  if (x.type === "password") {
    x.type = "text";
  } else {
    x.type = "password";
  }
}

// ---------- Konfirmasi ----------

// Teksnya diatur di notes.js. Hasilnya true kalau user klik tombol "ya".
function askConfirm(name, movieTitle, author = "") {
  function fill(text) {
    return text.replace(/{judul}|{penulis}/g, function(word) { return word === "{judul}" ? movieTitle : author })
  }

  let note = isOpposite() ? NOTES_CALM[name] : NOTES[name]
  let element = document.getElementById("confirm-modal")
  let modal = bootstrap.Modal.getOrCreateInstance(element)
  let yesButton = document.getElementById("confirm-yes")
  let answer = false

  document.getElementById("confirm-title").textContent = fill(note.title)
  document.getElementById("confirm-message").textContent = fill(note.message)
  document.getElementById("confirm-no").textContent = note.no
  yesButton.textContent = note.yes

  return new Promise(function(resolve) {
    yesButton.onclick = function() {
      answer = true
      modal.hide()
    }
    // Jalan juga kalau user nutup lewat Batal, tombol Esc, atau klik di luar
    element.addEventListener("hidden.bs.modal", function() { resolve(answer) }, { once: true })
    modal.show()
  })
}

// ---------- Potongan tampilan ----------

// Ubah karakter khusus HTML jadi teks biasa, supaya input user
// tidak dijalankan sebagai HTML/script (mencegah XSS)
function escapeHTML(text) {
  return text
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;")
}

function formatTime(time) {
  return new Date(time).toLocaleString("en-GB", { dateStyle: "short", timeStyle: "short" })
}

// Dipakai di Red Carpet
function posterImage(item) {
  if (item.image === "") {
    return `<div class="article-img no-poster" aria-hidden="true"></div>`
  }
  return `<img src="${escapeHTML(item.image)}" alt="Poster ${escapeHTML(item.title)}" loading="lazy" class="article-img">`
}

// Rating rata-rata bisa desimal dan nggak pakai label, karena label itu pendapat satu orang
function ratingText(rating, label) {
  if (rating === 0) {
    return `<small class="text-body-secondary">${escapeHTML(t("noRating"))}</small>`
  }
  let number = Number.isInteger(rating) ? rating : rating.toFixed(1)
  return `<p class="rating">${number}/5${label ? " · " + escapeHTML(label) : ""}</p>`
}

// Kalau nggak ada foto, yang tampil huruf pertama namanya
function smallAvatar(name, photo) {
  if (photo !== "") {
    return `<img src="${escapeHTML(photo)}" alt="" class="avatar avatar-small">`
  }
  let initial = Array.from(name)[0].toUpperCase()
  return `<span class="avatar avatar-initial avatar-small" aria-hidden="true">${escapeHTML(initial)}</span>`
}

// ---------- Jalan pas halaman pertama dibuka ----------

async function start() {
  applyTone() // sebelum nunggu backend, supaya teksnya nggak kedip
  try {
    user = await callAPI("GET", "/api/me")
  } catch {
    user = null // belum login
  }
  renderLogin()
  showPage()
}

start()

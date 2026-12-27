const MAX_PREVIEW = 150
const MAX_IMAGE_BYTES = 10 * 1024 * 1024 // 10 MB, samain dengan backend/image.go

let articles = []
let user = null // null artinya belum login

let form = document.getElementById("review-form")
let loginForm = document.getElementById("login-form")
let registerForm = document.getElementById("register-form")
let titleInput = document.getElementById("review-title")
let imageInput = document.getElementById("review-image")
let textarea = document.getElementById("review-content")
let container = document.getElementById("article-list")
let submitButton = document.getElementById("review-submit")

form.addEventListener("submit", function(event) {
  event.preventDefault()
  handleSubmit()
})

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
  try {
    response = await fetch(path, options)
  } catch {
    throw new Error(t("serverDown"))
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
    user = null
    renderLogin()
    showError("login-error", t("sessionExpired"))
    location.hash = "#login"
    return
  }
  showError(id, error.message)
}

// ---------- Akun ----------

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
  loginForm.reset()
  registerForm.reset()
  document.getElementById("Password").type = "password"
  renderLogin()
  location.hash = "" // balik ke halaman utama
  await loadArticles()
}

async function handleLogout() {
  location.hash = ""
  try {
    await callAPI("POST", "/api/logout")
  } catch (error) {
    showError("list-error", error.message)
    return
  }
  user = null
  form.reset()
  showError("review-error", "")
  showAuthForm("login")
  renderLogin()
  await loadArticles()
}

// Atur bagian mana yang tampil sesuai status login
function renderLogin() {
  let isLoggedIn = user !== null

  document.getElementById("publish-area").classList.toggle("d-none", !isLoggedIn)
  document.getElementById("user-info").classList.toggle("d-none", !isLoggedIn)
  document.getElementById("login-message").classList.toggle("d-none", isLoggedIn)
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
function askConfirm(name, movieTitle) {
  let note = isOpposite() ? NOTES_CALM[name] : NOTES[name]
  let element = document.getElementById("confirm-modal")
  let modal = bootstrap.Modal.getOrCreateInstance(element)
  let yesButton = document.getElementById("confirm-yes")
  let answer = false

  document.getElementById("confirm-title").textContent = note.title
  document.getElementById("confirm-message").textContent = note.message.replaceAll("{judul}", function() { return movieTitle })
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

// ---------- Review ----------

async function loadArticles() {
  try {
    articles = await callAPI("GET", "/api/reviews")
    sortArticles()
    showError("list-error", "")
    render()
  } catch (error) {
    showError("list-error", error.message)
  }
}

// Urutannya diatur di halaman Settings
function sortArticles() {
  let byLikes = localStorage.getItem(SORT_KEY) === "likes"

  articles.sort(function(a, b) {
    if (byLikes && a.likes !== b.likes) {
      return b.likes - a.likes
    }
    return b.id - a.id
  })
}

async function toggleLike(pos, button) {
  let article = articles[pos]

  if (user === null) {
    location.hash = "#login"
    return
  }

  button.disabled = true
  try {
    await callAPI(article.liked ? "DELETE" : "PUT", `/api/reviews/${article.id}/like`)
    article.liked = !article.liked
    article.likes += article.liked ? 1 : -1
    button.outerHTML = likeButton(pos)
  } catch (error) {
    button.disabled = false
    handleError("list-error", error)
  }
}

async function handleSubmit() {
  let title = titleInput.value.trim()
  let content = textarea.value.trim()
  let image = imageInput.files[0]
  let rating = form.elements.rating.value // "" kalau belum milih bintang

  showError("review-error", "")
  if (title === "" || content === "" || rating === "" || !image) {
    showError("review-error", t("fillEverything"))
    return
  }
  if (image.size > MAX_IMAGE_BYTES) {
    showError("review-error", t("imageTooBig"))
    return
  }

  if (!await askConfirm("post", title)) {
    return
  }

  let data = new FormData()
  data.append("title", title)
  data.append("content", content)
  data.append("rating", rating)
  data.append("image", image)

  // Tombol dimatiin dulu supaya review nggak ke-post dua kali
  submitButton.disabled = true
  submitButton.textContent = t("sending")
  try {
    await callAPI("POST", "/api/reviews", data)
    form.reset()
    await loadArticles()
  } catch (error) {
    handleError("review-error", error)
  }
  submitButton.disabled = false
  submitButton.textContent = t("submit")
}

async function deleteArticle(pos) {
  let article = articles[pos]

  if (!await askConfirm("delete", article.title)) {
    return
  }

  try {
    await callAPI("DELETE", `/api/reviews/${article.id}`)
    await loadArticles()
  } catch (error) {
    handleError("list-error", error)
  }
}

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

function render() {
  if (articles.length === 0) {
    container.innerHTML = `<p class="text-body-secondary">${t("noReviews")}</p>`
    return
  }

  let html = ""
  for (let i = 0; i < articles.length; i++) {
    html += `
      <div class="card movie-card mb-3">
        ${posterImage(articles[i])}
        <div class="card-body">
          <h5 class="card-title mb-1">${escapeHTML(articles[i].title)}</h5>
          ${ratingText(articles[i].rating, articles[i].rating > 0 ? t("rating" + articles[i].rating) : "")}
          <div class="d-flex align-items-center gap-2 my-2">
            ${smallAvatar(articles[i].author, articles[i].authorPhoto)}
            <small class="text-body-secondary">
              ${escapeHTML(t("byline", { author: articles[i].author, time: formatTime(articles[i].time) }))}
            </small>
          </div>
          <p class="card-text review-text" id="content-${i}">${escapeHTML(getPreview(articles[i].content))}</p>
          <div class="d-flex flex-wrap gap-2">
            ${likeButton(i)}
            ${readMoreButton(i)}
            ${deleteButton(i)}
          </div>
        </div>
      </div>
    `
  }
  container.innerHTML = html
}

// Dipakai di halaman utama dan Red Carpet
function posterImage(item) {
  if (item.image === "") {
    return ""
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

function getPreview(content) {
  if (content.length <= MAX_PREVIEW) {
    return content
  }
  return content.slice(0, MAX_PREVIEW) + "..."
}

// Tombol cuma muncul kalau isi review-nya kepanjangan
function readMoreButton(pos) {
  if (articles[pos].content.length <= MAX_PREVIEW) {
    return ""
  }
  return `<button class="btn btn-sm btn-outline-secondary" onclick="toggleReadMore(${pos}, this)">${t("readMore")}</button>`
}

function likeButton(pos) {
  let article = articles[pos]
  let style = article.liked ? "liked" : ""
  return `<button class="btn btn-sm btn-like ${style}" aria-pressed="${article.liked}" aria-label="Like, ${article.likes}" onclick="toggleLike(${pos}, this)">♥ ${article.likes}</button>`
}

// Tombol cuma muncul di review milik sendiri. Backend tetap ngecek lagi.
function deleteButton(pos) {
  if (!articles[pos].isMine) {
    return ""
  }
  return `<button class="btn btn-sm btn-outline-danger" onclick="deleteArticle(${pos})">${t("delete")}</button>`
}

function toggleReadMore(pos, button) {
  let text = document.getElementById(`content-${pos}`)

  let isOpen = button.dataset.open === "yes"

  if (isOpen) {
    text.textContent = getPreview(articles[pos].content)
    button.textContent = t("readMore")
    button.dataset.open = "no"
  } else {
    text.textContent = articles[pos].content
    button.textContent = t("showLess")
    button.dataset.open = "yes"
  }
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
  await loadArticles()
  showPage()
}

start()

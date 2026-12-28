const MAX_PREVIEW = 150
const MAX_IMAGE_BYTES = 10 * 1024 * 1024 // 10 MB, samain dengan backend/image.go

let articles = []
let user = null // null artinya belum login

let form = document.getElementById("review-form")
let loginForm = document.getElementById("login-form")
let registerForm = document.getElementById("register-form")
let reviewMovie = createMoviePicker("review-movie", editIfReviewed)
let editingId = null // null artinya lagi nulis review baru
let savedDraft = null // draf review baru yang disimpan selama user ngedit review lain
let draftOwner = null // email pemilik isi form waktu session-nya habis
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

document.getElementById("review-cancel").addEventListener("click", leaveEdit)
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
    draftOwner = user.email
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
  // Isi form cuma dibalikin ke pemiliknya, jangan sampai kelihatan akun lain
  if (draftOwner !== null && draftOwner !== user.email) {
    resetForm()
  }
  draftOwner = null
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
  resetForm()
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

// ---------- Form review: nulis baru atau edit ----------

function showFormMode() {
  let isEditing = editingId !== null
  document.getElementById("review-form-title").textContent = t(isEditing ? "editTitle" : "writeTitle")
  document.getElementById("review-cancel").classList.toggle("d-none", !isEditing)
  submitButton.textContent = t(isEditing ? "save" : "submit")
}

// Kosongin form dan semua drafnya
function resetForm() {
  editingId = null
  savedDraft = null
  form.reset()
  reviewMovie.reset()
  document.getElementById("review-note").classList.add("d-none")
  showError("review-error", "")
  showFormMode()
}

// Selesai edit: draf review baru yang tadi disimpan dibalikin
function leaveEdit() {
  let draft = savedDraft
  resetForm()
  if (draft !== null) {
    fillDraft(draft)
  }
}

function currentDraft() {
  return { movie: reviewMovie.getMovie(), content: textarea.value, rating: form.elements.rating.value }
}

function fillDraft(draft) {
  textarea.value = draft.content
  form.elements.rating.value = draft.rating
  if (draft.movie !== null) {
    reviewMovie.setMovie(draft.movie)
  }
}

function isEditChanged() {
  let article = articles.find(function(article) { return article.id === editingId })
  let draft = currentDraft()
  // Server nyimpen Enter sebagai \r\n, browser nulisnya \n
  return article !== undefined && (draft.content !== article.content.replaceAll("\r\n", "\n") || Number(draft.rating) !== article.rating)
}

async function startEdit(pos) {
  let article = articles[pos]
  if (editingId === article.id) { // udah lagi diedit, jangan sampai ketikannya balik ke awal
    form.scrollIntoView()
    return
  }
  if (editingId !== null && isEditChanged()) {
    if (!await askConfirm("dropEdit", movieTitle(reviewMovie.getMovie()))) {
      return
    }
  }

  let draft = editingId === null ? currentDraft() : savedDraft
  resetForm()
  savedDraft = draft
  editingId = article.id
  textarea.value = article.content
  form.elements.rating.value = article.rating
  reviewMovie.lock({ title: article.title, year: article.year, poster: article.image })
  showFormMode()
  bootstrap.Collapse.getOrCreateInstance(form, { toggle: false }).show()
  form.scrollIntoView()
  textarea.focus({ preventScroll: true })
}

// Satu orang satu review per film. Kalau udah pernah, form-nya pindah ke mode edit.
function editIfReviewed(movie) {
  let pos = articles.findIndex(function(article) { return article.isMine && article.movieId === movie.id })
  if (pos === -1) {
    return
  }
  // Yang udah telanjur diketik langsung dipakai buat edit
  let draft = currentDraft()
  startEdit(pos)
  if (draft.content.trim() !== "") {
    textarea.value = draft.content
  }
  if (draft.rating !== "") {
    form.elements.rating.value = draft.rating
  }
  // Kalau edit-nya batal, ketikannya tetap balik. Filmnya nggak, karena udah pernah di-review.
  savedDraft = { ...draft, movie: null, usedInEdit: true }
  let note = document.getElementById("review-note")
  note.textContent = t("alreadyReviewed")
  note.classList.remove("d-none")
}

async function handleSubmit() {
  let content = textarea.value.trim()
  let movie = reviewMovie.getMovie()
  let rating = form.elements.rating.value // "" kalau belum milih bintang

  showError("review-error", "")
  if (movie === null || content === "" || rating === "") {
    showError("review-error", t("fillEverything"))
    return
  }

  let isEditing = editingId !== null
  if (!isEditing && !await askConfirm("post", movieTitle(movie))) {
    return
  }

  let data = new FormData()
  if (!isEditing) {
    data.append("movieId", movie.id)
  }
  data.append("content", content)
  data.append("rating", rating)

  // Tombol dimatiin dulu supaya review nggak ke-post dua kali
  submitButton.disabled = true
  submitButton.textContent = t("sending")
  try {
    await callAPI(isEditing ? "PUT" : "POST", isEditing ? `/api/reviews/${editingId}` : "/api/reviews", data)
    if (savedDraft !== null && savedDraft.usedInEdit) {
      savedDraft = null // udah kesimpan lewat edit
    }
    leaveEdit()
    await loadArticles()
  } catch (error) {
    handleError("review-error", error)
  }
  submitButton.disabled = false
  showFormMode()
}

async function deleteArticle(pos) {
  let article = articles[pos]

  if (!await askConfirm(article.isMine ? "delete" : "deleteOther", movieTitle(article), article.author)) {
    return
  }

  try {
    await callAPI("DELETE", `/api/reviews/${article.id}`)
    if (editingId === article.id) {
      leaveEdit()
    }
    await loadArticles()
  } catch (error) {
    handleError("list-error", error)
  }
}

// Cuma admin yang punya tombolnya. Backend tetap ngecek lagi.
async function toggleBlock(pos) {
  let article = articles[pos]
  if (!await askConfirm(article.authorBlocked ? "unblock" : "block", movieTitle(article), article.author)) {
    return
  }

  try {
    await callAPI(article.authorBlocked ? "DELETE" : "PUT", `/api/reviews/${article.id}/author/block`)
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
          <h5 class="card-title mb-1">${escapeHTML(movieTitle(articles[i]))}</h5>
          ${ratingText(articles[i].rating, articles[i].rating > 0 ? t("rating" + articles[i].rating) : "")}
          <div class="d-flex align-items-center gap-2 my-2">
            ${smallAvatar(articles[i].author, articles[i].authorPhoto)}
            <small class="text-body-secondary">
              ${escapeHTML(t("byline", { author: articles[i].author, time: formatTime(articles[i].time) }))}${articles[i].edited ? " · " + escapeHTML(t("edited")) : ""}
            </small>
          </div>
          <p class="card-text review-text" id="content-${i}">${escapeHTML(getPreview(articles[i].content))}</p>
          <div class="d-flex flex-wrap gap-2">
            ${likeButton(i)}
            ${readMoreButton(i)}
            ${editButton(i)}
            ${deleteButton(i)}
            ${blockButton(i)}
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

// Edit cuma buat review sendiri. Hapus buat review sendiri, dan semua review kalau admin. Backend tetap ngecek lagi.
function editButton(pos) {
  if (!articles[pos].isMine) {
    return ""
  }
  return `<button class="btn btn-sm btn-outline-secondary" onclick="startEdit(${pos})">${t("edit")}</button>`
}

function deleteButton(pos) {
  if (!articles[pos].isMine && !(user !== null && user.isAdmin)) {
    return ""
  }
  return `<button class="btn btn-sm btn-outline-danger" onclick="deleteArticle(${pos})">${t("delete")}</button>`
}

function blockButton(pos) {
  let article = articles[pos]
  if (!article.canBlock) {
    return ""
  }
  return `<button class="btn btn-sm btn-outline-danger" onclick="toggleBlock(${pos})">${t(article.authorBlocked ? "unblock" : "block")}</button>`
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
  showFormMode()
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

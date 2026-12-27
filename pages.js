// Isi file ini: pindah halaman, bahasa, Red Carpet, Profile, dan Settings

const THEME_KEY = "lettersquare-theme"
const TEXT_KEY = "lettersquare-text"
const SORT_KEY = "lettersquare-sort"

let movies = []

// ---------- Bahasa ----------

function isOpposite() {
  return localStorage.getItem(THEME_KEY) === "opposite"
}

// Ambil teks dari notes.js sesuai tema, lalu isi bagian {...}
function t(name, values = {}) {
  let text = isOpposite() ? TEXTS[name].calm : TEXTS[name].sharp

  for (let key in values) {
    text = text.replaceAll(`{${key}}`, function() { return values[key] })
  }
  return text
}

// Tukar teks di index.html, termasuk nama logo buat pembaca layar. Teks aslinya disimpan dulu biar bisa balik lagi.
function applyTone() {
  document.getElementById("logo").setAttribute("aria-label", isOpposite() ? "Heckle, crossed out, now Usher" : "Heckle")

  document.querySelectorAll("[data-calm]").forEach(function(element) {
    if (element.dataset.sharp === undefined) {
      element.dataset.sharp = element.textContent
    }
    element.textContent = isOpposite() ? element.dataset.calm : element.dataset.sharp
  })

  document.querySelectorAll("[data-calm-placeholder]").forEach(function(element) {
    if (element.dataset.sharpPlaceholder === undefined) {
      element.dataset.sharpPlaceholder = element.placeholder
    }
    element.placeholder = isOpposite() ? element.dataset.calmPlaceholder : element.dataset.sharpPlaceholder
  })
}

// ---------- Pindah halaman ----------

// Halaman dipilih dari bagian # di alamat, misalnya localhost:8080/#red-carpet
function showPage() {
  let pages = ["login", "red-carpet", "profile", "settings"]
  let name = location.hash.replace("#", "")

  // Udah login, jadi nggak perlu lihat form login lagi
  if (name === "login" && user !== null) {
    location.hash = ""
    return
  }

  let current = pages.includes(name) ? name : "home"

  for (let page of ["home", ...pages]) {
    document.getElementById(`page-${page}`).classList.toggle("d-none", page !== current)
  }

  document.querySelectorAll(".nav-link").forEach(function(link) {
    let isActive = link.getAttribute("href") === `#${current}`
    link.classList.toggle("active", isActive)
    if (isActive) {
      link.setAttribute("aria-current", "page")
    } else {
      link.removeAttribute("aria-current")
    }
  })

  // Di HP, menu ditutup lagi setelah diklik
  let menu = bootstrap.Collapse.getInstance(document.getElementById("navbarNav"))
  if (menu) {
    menu.hide()
  }

  window.scrollTo(0, 0)

  if (current === "red-carpet") {
    loadOscar()
  }
  if (current === "profile") {
    showError("profile-error", "")
    showError("profile-success", "")
  }
}

window.addEventListener("hashchange", showPage)

// ---------- Red Carpet ----------

async function loadOscar() {
  try {
    movies = await callAPI("GET", "/api/oscar")
    showError("oscar-error", "")
    renderOscar()
  } catch (error) {
    showError("oscar-error", error.message)
  }
}

function renderOscar() {
  let list = document.getElementById("oscar-list")

  if (movies.length === 0) {
    list.innerHTML = `<p class="text-body-secondary">${escapeHTML(t("noMovies"))}</p>`
    return
  }

  let html = ""
  let rank = 0
  for (let i = 0; i < movies.length; i++) {
    let movie = movies[i]
    let isPinned = movie.pinId !== 0
    if (!isPinned) {
      rank++
    }

    html += `
      <div class="card movie-card mb-3">
        ${posterImage(movie)}
        <div class="card-body">
          <span class="badge badge-accent mb-2">${isPinned ? escapeHTML(t("handPicked")) : "#" + rank}</span>
          <h5 class="card-title mb-1">${escapeHTML(movie.title)}</h5>
          ${ratingText(movie.rating, "")}
          <p class="card-text text-body-secondary mb-2">${escapeHTML(t("reviewers", { count: movie.reviewers }))}</p>
          ${topReview(movie.topReview)}
          ${unpinButton(i)}
        </div>
      </div>
    `
  }
  list.innerHTML = html
}

function topReview(review) {
  if (review === null) {
    return `<p class="card-text">${escapeHTML(t("noTopReview"))}</p>`
  }
  return `
    <div class="top-review ps-3 mb-3">
      <strong>${escapeHTML(t("topReview"))} (♥ ${review.likes})</strong>
      <p class="mb-1 review-text">${escapeHTML(review.content)}</p>
      <small class="text-body-secondary">${escapeHTML(t("byline", { author: review.author, time: formatTime(review.time) }))}</small>
    </div>
  `
}

// Cuma admin yang lihat tombol ini. Backend tetap ngecek lagi.
function unpinButton(pos) {
  if (movies[pos].pinId === 0 || user === null || !user.isAdmin) {
    return ""
  }
  return `<button class="btn btn-sm btn-outline-danger" onclick="unpinMovie(${pos})">${escapeHTML(t("unpin"))}</button>`
}

async function unpinMovie(pos) {
  let movie = movies[pos]
  if (!await askConfirm("unpin", movie.title)) {
    return
  }
  try {
    await callAPI("DELETE", `/api/oscar/${movie.pinId}`)
    await loadOscar()
  } catch (error) {
    handleError("oscar-error", error)
  }
}

document.getElementById("pin-form").addEventListener("submit", async function(event) {
  event.preventDefault()
  let pinForm = event.target
  let image = document.getElementById("pin-image").files[0]

  if (image && image.size > MAX_IMAGE_BYTES) {
    showError("oscar-error", t("imageTooBig"))
    return
  }

  let data = new FormData()
  data.append("title", document.getElementById("pin-title").value)
  if (image) {
    data.append("image", image)
  }

  try {
    await callAPI("POST", "/api/oscar", data)
    pinForm.reset()
    await loadOscar()
  } catch (error) {
    handleError("oscar-error", error)
  }
})

// ---------- Profile ----------

function renderProfile() {
  let isLoggedIn = user !== null
  document.getElementById("profile-guest").classList.toggle("d-none", isLoggedIn)
  document.getElementById("profile-content").classList.toggle("d-none", !isLoggedIn)
  document.getElementById("profile-form").reset()

  if (!isLoggedIn) {
    return
  }

  let photo = document.getElementById("profile-photo")
  let initial = document.getElementById("profile-initial")
  let hasPhoto = user.photo !== ""

  photo.classList.toggle("d-none", !hasPhoto)
  initial.classList.toggle("d-none", hasPhoto)
  if (hasPhoto) {
    photo.src = user.photo
  }
  initial.textContent = Array.from(user.name)[0].toUpperCase()

  document.getElementById("profile-name").textContent = user.name
  document.getElementById("profile-email").textContent = user.email
  document.getElementById("profile-name-input").value = user.name
}

document.getElementById("profile-form").addEventListener("submit", async function(event) {
  event.preventDefault()
  let photo = document.getElementById("profile-photo-input").files[0]
  let button = document.getElementById("profile-submit")

  showError("profile-error", "")
  showError("profile-success", "")
  if (photo && photo.size > MAX_IMAGE_BYTES) {
    showError("profile-error", t("imageTooBig"))
    return
  }

  let data = new FormData()
  data.append("currentPassword", document.getElementById("profile-current-password").value)
  data.append("name", document.getElementById("profile-name-input").value)
  data.append("newPassword", document.getElementById("profile-new-password").value)
  if (photo) {
    data.append("photo", photo)
  }

  button.disabled = true
  try {
    user = await callAPI("PUT", "/api/profile", data)
    renderLogin()
    showError("profile-success", t("profileSaved"))
    await loadArticles() // alias di review ikut berubah
  } catch (error) {
    handleError("profile-error", error)
  }
  button.disabled = false
})

// ---------- Settings ----------

let oppositeSwitch = document.getElementById("setting-opposite")
let textSelect = document.getElementById("setting-text")
let sortSelect = document.getElementById("setting-sort")

oppositeSwitch.checked = isOpposite()
textSelect.value = localStorage.getItem(TEXT_KEY) || "normal"
sortSelect.value = localStorage.getItem(SORT_KEY) || "newest"

// Dipakai tombol di menu atas dan di Settings
function setTheme(opposite) {
  let root = document.documentElement
  localStorage.setItem(THEME_KEY, opposite ? "opposite" : "normal")
  root.classList.add("play") // animasi logo cuma jalan kalau tema diganti, bukan tiap buka halaman
  root.classList.toggle("opposite", opposite)
  root.dataset.bsTheme = opposite ? "light" : "dark"
  oppositeSwitch.checked = opposite
  applyTone()
  render()
  renderOscar()
}

oppositeSwitch.addEventListener("change", function() { setTheme(oppositeSwitch.checked) })
document.getElementById("theme-button").addEventListener("click", function() { setTheme(!isOpposite()) })

textSelect.addEventListener("change", function() {
  localStorage.setItem(TEXT_KEY, textSelect.value)
  document.documentElement.classList.toggle("big-text", textSelect.value === "big")
})

sortSelect.addEventListener("change", function() {
  localStorage.setItem(SORT_KEY, sortSelect.value)
  sortArticles()
  render()
})

document.getElementById("logout-all-button").addEventListener("click", async function() {
  if (!await askConfirm("logoutAll", "")) {
    return
  }
  try {
    await callAPI("POST", "/api/logout-all")
    user = null
    form.reset()
    showAuthForm("login")
    renderLogin()
    await loadArticles()
    location.hash = "#login"
  } catch (error) {
    handleError("settings-error", error)
  }
})

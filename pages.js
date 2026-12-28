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
  let pages = ["login", "movie", "red-carpet", "profile", "settings", "credits"]
  let [name, id] = location.hash.replace("#", "").split("/") // contoh: movie/550

  // Udah login, jadi nggak perlu lihat form login lagi
  if (name === "login" && user !== null) {
    location.hash = ""
    return
  }

  let current = pages.includes(name) ? name : "home"
  if (current === "movie" && !/^[1-9]\d{0,8}$/.test(id)) {
    current = "home"
  }

  let wasHome = !document.getElementById("page-home").classList.contains("d-none")
  if (wasHome && current !== "home") {
    homeScroll = window.scrollY
  }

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
  // "?." supaya halaman tetap tampil walau Bootstrap gagal diunduh
  window.bootstrap?.Collapse.getInstance(document.getElementById("navbarNav"))?.hide()

  window.scrollTo({ top: 0, behavior: "instant" })

  if (current === "home") {
    loadHome().then(function() {
      if (!wasHome) {
        window.scrollTo({ top: homeScroll, behavior: "instant" })
      }
    })
  }
  if (current === "movie") {
    loadMovie(Number(id))
  }

  if (current === "red-carpet") {
    loadOscar()
  }
  if (current === "profile") {
    showError("profile-error", "")
    showError("profile-success", "")
  }
}

window.addEventListener("hashchange", showPage)

// Klik logo di menu berarti mau ke paling atas, bukan ke posisi tadi
document.querySelector(".navbar-brand").addEventListener("click", function() { homeScroll = 0 })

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
          <h5 class="card-title mb-1">${movie.movieId > 0 ? movieLink({ id: movie.movieId }, escapeHTML(movieTitle(movie))) : escapeHTML(movieTitle(movie))}</h5>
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
      <strong>${escapeHTML(t("topReview"))} (${CLAP_ICON} ${review.likes})</strong>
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
  if (!await askConfirm("unpin", movieTitle(movie))) {
    return
  }
  try {
    await callAPI("DELETE", `/api/oscar/${movie.pinId}`)
    await loadOscar()
  } catch (error) {
    handleError("oscar-error", error)
  }
}

let pinMovie = createMoviePicker("pin-movie")

document.getElementById("pin-form").addEventListener("submit", async function(event) {
  event.preventDefault()
  let movie = pinMovie.getMovie()

  if (movie === null) {
    showError("oscar-error", t("pickMovie"))
    return
  }

  let data = new FormData()
  data.append("movieId", movie.id)

  try {
    await callAPI("POST", "/api/oscar", data)
    pinMovie.reset()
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
    forgetData() // alias di review ikut berubah
  } catch (error) {
    handleError("profile-error", error)
  }
  button.disabled = false
})

// ---------- Settings ----------

let oppositeSwitch = document.getElementById("setting-opposite")
let textSelect = document.getElementById("setting-text")

oppositeSwitch.checked = isOpposite()
textSelect.value = localStorage.getItem(TEXT_KEY) || "normal"

// Dipakai tombol di menu atas dan di Settings
function setTheme(opposite) {
  let root = document.documentElement
  localStorage.setItem(THEME_KEY, opposite ? "opposite" : "normal")
  root.classList.add("play") // animasi logo cuma jalan kalau tema diganti, bukan tiap buka halaman
  void root.offsetWidth // tulisan "Usher" baru dimunculin sekarang, jadi browser perlu gambar posisi awalnya dulu
  showBrand(opposite)
  oppositeSwitch.checked = opposite
  applyTone()
  renderHome()
  renderMovie()
  renderOscar()
}

oppositeSwitch.addEventListener("change", function() { setTheme(oppositeSwitch.checked) })
document.getElementById("theme-button").addEventListener("click", function() { setTheme(!isOpposite()) })

textSelect.addEventListener("change", function() {
  localStorage.setItem(TEXT_KEY, textSelect.value)
  document.documentElement.classList.toggle("big-text", textSelect.value === "big")
})

document.getElementById("logout-all-button").addEventListener("click", async function() {
  if (!await askConfirm("logoutAll", "")) {
    return
  }
  try {
    await callAPI("POST", "/api/logout-all")
    user = null
    clearDrafts()
    forgetData()
    showAuthForm("login")
    renderLogin()
    location.hash = "#login"
  } catch (error) {
    handleError("settings-error", error)
  }
})

// Halaman film: celetukan besar, form review, sebaran rating, dan daftar review.
// Alamatnya #movie/ID, dan ID-nya sama dengan ID di TMDB.

const QUIP_LENGTH = 120 // samain dengan quipLength di backend/movies.go
const TIDY_KEY = "lettersquare-tidy"

let movie = null // film yang lagi dibuka
let movieRequest = 0 // jawaban telat buat film sebelumnya diabaikan
let isFormOpen = false
let openFormNext = false // buka form begitu halaman film berikutnya siap
let drafts = new Map() // ketikan yang belum dikirim, per ID film

let form = document.getElementById("review-form")
let textarea = document.getElementById("review-content")
let submitButton = document.getElementById("review-submit")

// ---------- Ambil data ----------

async function loadMovie(id) {
  let request = ++movieRequest
  if (movie !== null && movie.id !== id) {
    movie = null
    isFormOpen = false
    renderMovie()
  }

  let sort = movieSort()
  let result
  try {
    result = await callAPI("GET", `/api/movies/${id}?sort=${sort}`).catch(function(error) {
      // Belum ada yang review, jadi datanya diambil dari TMDB
      if (error.status === 404 && user !== null) {
        return callAPI("GET", `/api/movies/${id}/lookup`)
      }
      throw error
    })
  } catch (error) {
    if (request === movieRequest) {
      movie = null
      isFormOpen = false
      renderMovie()
      handleError("movie-error", error)
    }
    return
  }
  if (request !== movieRequest) {
    return
  }

  movie = result
  movie.last = lastID(movie.reviews)
  movie.pinned = null // review yang baru dikirim, tampil di atas sekali itu aja
  showError("movie-error", "")
  renderMovie()
  if (openFormNext) {
    openFormNext = false
    openForm()
  }
}

function movieSort() {
  return localStorage.getItem(SORT_KEY) === "newest" ? "newest" : "likes"
}

function lastID(reviews) {
  return reviews.length === 0 ? 0 : reviews[reviews.length - 1].id
}

async function loadMoreReviews(button) {
  let current = movie
  button.disabled = true
  try {
    let page = await callAPI("GET", `/api/movies/${movie.id}/reviews?sort=${movieSort()}&after=${movie.last}`)
    if (current !== movie) {
      return
    }
    let shown = new Set(movie.reviews.map(function(review) { return review.id }))
    movie.reviews.push(...page.reviews.filter(function(review) { return !shown.has(review.id) }))
    movie.last = lastID(page.reviews)
    movie.more = page.more
    renderMovie()
  } catch (error) {
    button.disabled = false
    handleError("movie-error", error)
  }
}

// ---------- Tampilan ----------

function renderMovie() {
  let top = document.getElementById("movie-top")
  let rest = document.getElementById("movie-rest")
  if (movie === null) {
    top.innerHTML = ""
    rest.innerHTML = ""
    showForm()
    return
  }

  let hasReview = movie.quip !== null
  let whole = hasReview ? `<button type="button" class="btn btn-link p-0" onclick="showWholeReview(${movie.quip.id})">${escapeHTML(t("wholeQuote"))}</button>` : ""
  let label = movie.applauded ? "topQuote" : "freshQuote"
  top.innerHTML = `
    <div class="film-top">
      ${bigPoster(movie)}
      <div class="film-head">
        <h1 class="film-title">${escapeHTML(movieTitle(movie))}</h1>
        ${movieScore(movie)}
      </div>
      ${hasReview ? quoteBlock(movie.quip, label, whole) : emptyQuote()}
      <div class="actions">
        <button type="button" id="write-button" class="btn btn-accent" onclick="openForm()">${escapeHTML(t(movie.mine === null ? "writeMovie" : "rewriteMovie"))}</button>
      </div>
    </div>
  `
  showForm()
  rest.innerHTML = hasReview ? ratingSpread() + reviewList() : ""
}

function ratingSpread() {
  let most = Math.max(...movie.spread, 1)
  let rows = [5, 4, 3, 2, 1].map(function(stars) {
    let count = movie.spread[stars - 1]
    return `
      <div class="spread-row">
        <span>${stars}★</span>
        <div class="spread-bar" aria-hidden="true"><i style="width: ${count / most * 100}%"></i></div>
        <span class="text-end">${count}</span>
      </div>
    `
  }).join("")
  return `<section class="spread"><h3 class="section-title">${escapeHTML(t("spreadTitle"))}</h3>${rows}</section>`
}

function reviewList() {
  let reviews = movie.reviews
  if (movie.pinned !== null) {
    reviews = [movie.pinned, ...reviews.filter(function(review) { return review.id !== movie.pinned.id })]
  }
  let sort = movieSort()
  let options = ["likes", "newest"].map(function(value) {
    return `<button type="button" class="btn btn-link sort-option" aria-pressed="${value === sort}" onclick="changeSort('${value}')">${escapeHTML(t("sort_" + value))}</button>`
  }).join("")
  let more = movie.more ? `<button type="button" class="btn btn-outline-secondary more" onclick="loadMoreReviews(this)">${escapeHTML(t("more"))}</button>` : ""

  return `
    <section>
      <h3 class="section-title">${escapeHTML(t("reviewsTitle"))}</h3>
      <div class="sort">${options}</div>
      ${reviews.map(reviewArticle).join("")}
      ${more}
    </section>
  `
}

function reviewArticle(review) {
  let edited = review.edited ? " · " + escapeHTML(t("edited")) : ""
  return `
    <article class="review" id="review-${review.id}" tabindex="-1">
      <div class="d-flex flex-wrap align-items-center gap-2">
        ${smallAvatar(review.author, review.authorPhoto)}
        <span class="text-break">${escapeHTML(t("author", { author: review.author }))}</span>
        ${reviewRating(review)}
        <small class="text-body-secondary">${escapeHTML(formatTime(review.time))}${edited}</small>
      </div>
      <p class="review-text">${escapeHTML(review.content)}</p>
      <div class="d-flex flex-wrap gap-2">
        ${likeButton(review)}
        ${editButton(review)}
        ${deleteButton(review)}
        ${blockButton(review)}
      </div>
    </article>
  `
}

async function changeSort(sort) {
  localStorage.setItem(SORT_KEY, sort)
  await loadMovie(movie.id)
}

async function showWholeReview(id) {
  let article = document.getElementById(`review-${id}`)
  if (article === null) {
    await changeSort("likes") // di urutan ini celetukannya pasti ada di muatan pertama
    article = document.getElementById(`review-${id}`)
  }
  if (article !== null) {
    article.scrollIntoView()
    article.focus({ preventScroll: true })
  }
}

// ---------- Potongan tampilan, dipakai juga di beranda ----------

function tmdbImage(path, size) {
  return `https://image.tmdb.org/t/p/${size}${path}`
}

// Di HP cukup gambar kecil, jadi halamannya ringan
function bigPoster(movie) {
  if (movie.poster === "") {
    return `<div class="film-poster no-poster" aria-hidden="true"></div>`
  }
  return `
    <picture>
      <source media="(min-width: 768px)" srcset="${escapeHTML(tmdbImage(movie.poster, "w342"))}">
      <img class="film-poster" src="${escapeHTML(tmdbImage(movie.poster, "w185"))}" alt="Poster ${escapeHTML(movie.title)}">
    </picture>
  `
}

function smallPoster(movie) {
  if (movie.poster === "") {
    return `<div class="film-poster no-poster"></div>`
  }
  return `<img class="film-poster" src="${escapeHTML(tmdbImage(movie.poster, "w154"))}" alt="" loading="lazy">`
}

function movieScore(movie) {
  if (movie.reviewers === 0) {
    return `<p class="film-score"><span>${escapeHTML(t("noRating"))}</span></p>`
  }
  let people = t(movie.reviewers === 1 ? "oneCritic" : "manyCritics", { count: movie.reviewers })
  return `<p class="film-score">${movie.average.toFixed(1)}/5 <span>· ${escapeHTML(people)}</span></p>`
}

function reviewRating(review) {
  return ratingText(review.rating, review.rating > 0 ? t("rating" + review.rating) : "")
}

function emptyQuote() {
  return `<div class="quote"><p class="quote-text">${escapeHTML(t("noReviews"))}</p></div>`
}

// whole: tautan ke review lengkap, cuma muncul kalau celetukannya dipotong
function quoteBlock(quip, label, whole) {
  let tidied = tidyWords(quip.content)
  let canTidy = isOpposite() && tidied.count > 0
  let isTidy = localStorage.getItem(TIDY_KEY) !== "off" // nyala dari awal
  let text = canTidy && isTidy ? tidied.html : escapeHTML(quip.content)
  let toggle = !canTidy ? "" : `
    <label class="tidy form-check form-switch">
      <input class="form-check-input" type="checkbox" role="switch" ${isTidy ? "checked" : ""} onchange="toggleTidy(this)">
      <span>Let the usher tidy this up</span>
    </label>
  `
  return `
    <figure class="quote">
      <p class="quote-label">${escapeHTML(t(label))}</p>
      <blockquote class="quote-text ${quip.content.length > 70 ? "long" : ""}">“${text}”</blockquote>
      ${toggle}
      <figcaption class="quote-by">
        ${smallAvatar(quip.author, quip.authorPhoto)}
        <span class="text-break">${escapeHTML(t("author", { author: quip.author }))}</span>
        ${reviewRating(quip)}
        ${likeButton(quip)}
        ${quip.cut ? whole : ""}
      </figcaption>
    </figure>
  `
}

function toggleTidy(input) {
  localStorage.setItem(TIDY_KEY, input.checked ? "on" : "off")
  let page = input.closest("#page-home") ? "#page-home" : "#page-movie"
  renderHome()
  renderMovie()
  document.querySelector(`${page} .tidy input`).focus({ preventScroll: true })
}

function likeButton(review) {
  let style = review.liked ? "liked" : ""
  return `<button type="button" class="btn btn-sm btn-like ${style}" data-review="${review.id}" aria-pressed="${review.liked}" aria-label="${escapeHTML(t("clap", { count: review.likes }))}" onclick="toggleLike(${review.id})">${CLAP_ICON} <span>${review.likes}</span></button>`
}

// Edit cuma buat review sendiri. Hapus buat review sendiri, dan semua review kalau admin. Backend tetap ngecek lagi.
function editButton(review) {
  if (!review.isMine) {
    return ""
  }
  return `<button type="button" class="btn btn-sm btn-outline-secondary" onclick="openForm()">${escapeHTML(t("edit"))}</button>`
}

function deleteButton(review) {
  if (!review.isMine && !(user !== null && user.isAdmin)) {
    return ""
  }
  return `<button type="button" class="btn btn-sm btn-outline-danger" onclick="deleteReview(${review.id})">${escapeHTML(t("delete"))}</button>`
}

function blockButton(review) {
  if (!review.canBlock) {
    return ""
  }
  return `<button type="button" class="btn btn-sm btn-outline-danger" onclick="toggleBlock(${review.id})">${escapeHTML(t(review.authorBlocked ? "unblock" : "block"))}</button>`
}

// ---------- Tombol di review ----------

// Satu review bisa tampil di beberapa tempat, misalnya jadi celetukan dan ada di daftar
function loadedReviews(id) {
  let all = []
  if (home !== null && home.star !== null) {
    all.push(home.star.quip)
  }
  if (movie !== null) {
    all.push(movie.quip, movie.mine, movie.pinned, ...movie.reviews)
  }
  return all.filter(function(review) { return review !== null && review.id === id })
}

async function toggleLike(id) {
  if (user === null) {
    goToLogin()
    return
  }

  let reviews = loadedReviews(id)
  let liked = !reviews[0].liked
  let likes = reviews[0].likes + (liked ? 1 : -1)
  let buttons = document.querySelectorAll(`[data-review="${id}"]`)
  buttons.forEach(function(button) { button.disabled = true })
  try {
    await callAPI(liked ? "PUT" : "DELETE", `/api/reviews/${id}/like`)
    for (let review of new Set(reviews)) {
      review.liked = liked
      review.likes = likes
    }
    buttons.forEach(function(button) {
      button.classList.toggle("liked", liked)
      button.setAttribute("aria-pressed", liked)
      button.setAttribute("aria-label", t("clap", { count: likes }))
      button.querySelector("span").textContent = likes
    })
  } catch (error) {
    handleError(location.hash.startsWith("#movie/") ? "movie-error" : "home-error", error)
  }
  buttons.forEach(function(button) { button.disabled = false })
}

async function deleteReview(id) {
  let review = loadedReviews(id)[0]
  if (!await askConfirm(review.isMine ? "delete" : "deleteOther", movieTitle(movie), review.author)) {
    return
  }
  try {
    await callAPI("DELETE", `/api/reviews/${id}`)
    if (review.isMine) {
      closeForm()
    }
    home = null
    await loadMovie(movie.id)
  } catch (error) {
    handleError("movie-error", error)
  }
}

// Cuma admin yang punya tombolnya. Backend tetap ngecek lagi.
async function toggleBlock(id) {
  let review = loadedReviews(id)[0]
  if (!await askConfirm(review.authorBlocked ? "unblock" : "block", movieTitle(movie), review.author)) {
    return
  }
  try {
    await callAPI(review.authorBlocked ? "DELETE" : "PUT", `/api/reviews/${id}/author/block`)
    await loadMovie(movie.id)
  } catch (error) {
    handleError("movie-error", error)
  }
}

// ---------- Form review ----------

function openForm() {
  if (user === null) {
    openFormNext = true
    goToLogin()
    return
  }
  if (!isFormOpen) {
    isFormOpen = true
    let draft = drafts.get(movie.id) || movie.mine || { content: "", rating: 0 }
    form.reset()
    textarea.value = draft.content
    if (draft.rating > 0) {
      form.elements.rating.value = draft.rating
    }
    showError("review-error", "")
  }
  showForm()
  form.scrollIntoView()
  textarea.focus({ preventScroll: true })
}

// Batal atau selesai: ketikannya dibuang
function closeForm() {
  if (movie !== null) {
    drafts.delete(movie.id)
  }
  isFormOpen = false
  form.reset()
  showError("review-error", "")
  showForm()
}

// Dipakai waktu ganti akun, supaya ketikan orang lain nggak kelihatan
function clearDrafts() {
  drafts.clear()
  openFormNext = false
  closeForm()
}

function showForm() {
  let isOpen = isFormOpen && movie !== null
  let isEditing = isOpen && movie.mine !== null
  form.classList.toggle("d-none", !isOpen)
  document.getElementById("review-form-title").textContent = t(isEditing ? "editTitle" : "writeTitle")
  submitButton.textContent = t(isEditing ? "save" : "submit")
  showQuipPreview()
}

// Calon celetukan, sama persis dengan cara backend motongnya
function showQuipPreview() {
  let letters = Array.from(textarea.value.trim().replace(/\s+/g, " "))
  let isLong = letters.length > QUIP_LENGTH
  let text = letters.slice(0, QUIP_LENGTH).join("")
  if (isLong) {
    let space = letters.slice(0, QUIP_LENGTH + 1).lastIndexOf(" ")
    text = letters.slice(0, space > 0 ? space : QUIP_LENGTH).join("") + "…"
  }

  document.getElementById("quip-preview").classList.toggle("d-none", letters.length === 0)
  document.getElementById("quip-text").textContent = `“${text}”`
  document.getElementById("quip-count").textContent = t(isLong ? "quipLong" : "quipCount", { count: letters.length })
}

form.addEventListener("input", function() {
  drafts.set(movie.id, { content: textarea.value, rating: Number(form.elements.rating.value) })
  showQuipPreview()
})

document.getElementById("review-cancel").addEventListener("click", function() {
  closeForm()
  document.getElementById("write-button").focus()
})

form.addEventListener("submit", async function(event) {
  event.preventDefault()
  let content = textarea.value.trim()
  let rating = form.elements.rating.value // "" kalau belum milih bintang
  let current = movie
  let mine = movie.mine

  showError("review-error", "")
  if (content === "" || rating === "") {
    showError("review-error", t("fillEverything"))
    return
  }
  if (mine === null && !await askConfirm("post", movieTitle(movie))) {
    return
  }

  let data = new FormData()
  data.append("movieId", current.id)
  data.append("content", content)
  data.append("rating", rating)

  // Tombol dimatiin dulu supaya review nggak ke-post dua kali
  submitButton.disabled = true
  submitButton.textContent = t("sending")
  try {
    await callAPI(mine === null ? "POST" : "PUT", mine === null ? "/api/reviews" : `/api/reviews/${mine.id}`, data)
    drafts.delete(current.id)
    home = null
    if (movie === current) { // user belum pindah ke film lain
      closeForm()
      await loadMovie(current.id)
      showNewReview(mine === null)
    }
  } catch (error) {
    handleError("review-error", error)
    if (error.status === 409 && movie === current) {
      await loadMovie(current.id) // udah pernah review lewat tab lain, jadi form-nya pindah ke mode edit
    }
  }
  submitButton.disabled = false
  showForm()
})

function showNewReview(isNew) {
  if (movie === null || movie.mine === null) {
    return
  }
  if (isNew) {
    movie.pinned = movie.mine
    renderMovie()
  }
  let article = document.getElementById(`review-${movie.mine.id}`)
  if (article !== null) {
    article.scrollIntoView({ block: "center" })
    article.focus({ preventScroll: true })
  }
}

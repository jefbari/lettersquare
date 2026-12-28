// Beranda: satu celetukan besar, lalu film yang paling baru direview

let home = null // null artinya perlu diambil ulang dari backend
let homeScroll = 0 // supaya tombol Back balik ke posisi tadi
let isLoadingMore = false

let homePicker = createMoviePicker("home-movie", function(movie) {
  homePicker.reset()
  document.getElementById("home-movie").classList.add("d-none")
  openFormNext = true
  location.hash = `#movie/${movie.id}`
})

document.getElementById("post-button").addEventListener("click", function() {
  if (user === null) {
    goToLogin()
    return
  }
  let box = document.getElementById("home-movie")
  box.classList.toggle("d-none")
  if (!box.classList.contains("d-none")) {
    box.querySelector("input").focus()
  }
})

async function loadHome() {
  if (home === null) {
    try {
      home = await callAPI("GET", "/api/home")
      showError("home-error", "")
    } catch (error) {
      showError("home-error", error.message)
      return
    }
  }
  renderHome()
}

function renderHome() {
  if (home === null) {
    return
  }
  let star = document.getElementById("home-star")
  let list = document.getElementById("home-list")
  let more = document.getElementById("home-more")

  if (home.star === null) {
    star.innerHTML = `<div class="film-top">${emptyQuote()}</div>`
  } else {
    let label = { week: "starWeek", all: "topQuote", fresh: "freshQuote" }[home.starKind]
    star.innerHTML = `
      <div class="film-top home">
        ${movieLink(home.star, bigPoster(home.star), "film-poster-link")}
        <div class="film-head">
          <h2 class="film-title">${movieLink(home.star, escapeHTML(movieTitle(home.star)))}</h2>
          ${movieScore(home.star)}
        </div>
        ${quoteBlock(home.star.quip, label, `<a href="#movie/${home.star.id}">${escapeHTML(t("wholeQuote"))}</a>`)}
      </div>
    `
  }

  document.getElementById("home-list-section").classList.toggle("d-none", home.movies.length === 0)
  more.classList.toggle("d-none", home.next === 0)
  list.innerHTML = home.movies.map(function(movie) {
    return `
      <article class="film">
        ${movieLink(movie, smallPoster(movie), "film-poster-link")}
        <div>
          <h4>${movieLink(movie, escapeHTML(movieTitle(movie)))}</h4>
          ${movieScore(movie)}
          <p class="film-quip">“${escapeHTML(movie.quip.content)}”</p>
        </div>
      </article>
    `
  }).join("")
}

document.getElementById("home-more").addEventListener("click", async function(event) {
  if (isLoadingMore) { // klik dua kali dengan cepat cuma dihitung sekali
    return
  }
  let current = home
  isLoadingMore = true
  event.target.disabled = true
  try {
    let next = await callAPI("GET", `/api/home?after=${home.next}&star=${home.star.id}`)
    if (current === home) { // berandanya belum diambil ulang selama nunggu
      let shown = new Set([home.star.id, ...home.movies.map(function(movie) { return movie.id })])
      let firstNew = home.movies.length
      home.movies.push(...next.movies.filter(function(movie) { return !shown.has(movie.id) }))
      home.next = next.next
      showError("home-error", "")
      renderHome()
      // Pembaca layar dan keyboard lanjut dari film baru yang pertama
      document.querySelectorAll("#home-list h4 a")[firstNew]?.focus({ preventScroll: true })
    }
  } catch (error) {
    showError("home-error", error.message)
  }
  event.target.disabled = false
  isLoadingMore = false
})

// Link di poster dilewati keyboard dan pembaca layar, karena judulnya udah punya link yang sama
function movieLink(movie, html, className = "") {
  let extra = className === "" ? "" : `class="${className}" tabindex="-1" aria-hidden="true"`
  return `<a href="#movie/${movie.id}" ${extra}>${html}</a>`
}

// Kotak cari film. Dipakai di form review dan form admin Red Carpet.
// Daftar filmnya dari TMDB, lewat backend kita.

const SEARCH_DELAY = 400 // nunggu user berhenti ngetik, supaya hemat permintaan ke TMDB

// onChoose dipanggil waktu user milih film dari daftar
function createMoviePicker(id, onChoose = function() {}) {
  let box = document.getElementById(id)
  let input = box.querySelector("input")
  let status = box.querySelector(".movie-status")
  let list = box.querySelector(".movie-results")
  let chosenBox = box.querySelector(".movie-chosen")
  let chosen = null
  let timer = null
  let lastSearch = 0 // jawaban pencarian lama yang telat datang diabaikan

  async function search() {
    clearTimeout(timer)
    let query = input.value.trim()
    let current = ++lastSearch
    list.innerHTML = ""
    status.textContent = ""
    if (query.length < 2) {
      return
    }

    status.textContent = t("searching")
    try {
      let results = await callAPI("GET", "/api/movies/search?q=" + encodeURIComponent(query))
      if (current !== lastSearch) {
        return
      }
      status.textContent = results.length === 0 ? t("noResults") : ""
      for (let movie of results) {
        let button = document.createElement("button")
        button.type = "button"
        button.className = "movie-option"
        button.innerHTML = movieLabel(movie)
        button.addEventListener("click", function() { choose(movie) })
        list.append(button)
      }
    } catch (error) {
      if (current === lastSearch) {
        status.textContent = error.message
      }
    }
  }

  function choose(movie) {
    chosen = movie
    show()
    chosenBox.querySelector("button").focus()
    onChoose(movie)
  }

  function show() {
    clearTimeout(timer)
    lastSearch++
    list.innerHTML = ""
    status.textContent = ""
    input.value = ""
    input.classList.toggle("d-none", chosen !== null)
    chosenBox.classList.toggle("d-none", chosen === null)
    chosenBox.querySelector(".movie-chosen-label").innerHTML = chosen === null ? "" : movieLabel(chosen)
  }

  function reset() {
    chosenBox.querySelector("button").classList.remove("d-none")
    chosen = null
    show()
  }

  // Balikin film yang tadi udah dipilih user
  function setMovie(movie) {
    reset()
    chosen = movie
    show()
  }

  // Dipakai waktu edit: filmnya kelihatan, tapi nggak bisa diganti
  function lock(movie) {
    chosenBox.querySelector("button").classList.add("d-none")
    chosen = movie
    show()
  }

  input.addEventListener("input", function() {
    clearTimeout(timer)
    timer = setTimeout(search, SEARCH_DELAY)
  })
  input.addEventListener("keydown", function(event) {
    if (event.key === "Enter") {
      event.preventDefault() // Enter buat nyari, bukan ngirim form
      search()
    }
  })
  chosenBox.querySelector("button").addEventListener("click", function() {
    reset()
    input.focus()
  })

  return { reset: reset, setMovie: setMovie, lock: lock, getMovie: function() { return chosen } }
}

function movieLabel(movie) {
  let poster = movie.poster === "" ? `<span class="movie-thumb"></span>` : `<img src="${escapeHTML(movie.poster)}" alt="" class="movie-thumb">`
  return `${poster}<span>${escapeHTML(movieTitle(movie))}</span>`
}

// Tahun bikin film berjudul sama bisa dibedain
function movieTitle(movie) {
  return movie.year === "" ? movie.title : `${movie.title} (${movie.year})`
}

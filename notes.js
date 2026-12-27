// ============================================================
// ✏️  CUSTOM NOTES DI SINI
// Ganti teks di dalam tanda kutip, save, lalu refresh browser.
// {judul} otomatis diganti judul filmnya.
// ============================================================

// Konfirmasi buat tema normal
const NOTES = {
  // Muncul sebelum review di-post
  post: {
    title: "Ready for the premiere?",
    message: "Your take on \"{judul}\" goes public. Stand by every word.",
    yes: "Roll it",
    no: "One more take"
  },

  // Muncul sebelum review dihapus
  delete: {
    title: "Leave it on the cutting room floor?",
    message: "Your review of \"{judul}\" will be gone for good. No director's cut, no sequel.",
    yes: "Cut it",
    no: "Keep it"
  },

  // Muncul sebelum admin nurunin film dari Red Carpet
  unpin: {
    title: "Kick it off the red carpet?",
    message: "\"{judul}\" loses its spotlight. The reviews stay.",
    yes: "Kick it",
    no: "Let it stay"
  },

  // Muncul sebelum logout dari semua perangkat
  logoutAll: {
    title: "Clear the whole theater?",
    message: "Every device gets thrown out, including this one.",
    yes: "Everybody out",
    no: "Stay seated"
  }
}

// Konfirmasi buat tema opposite, versi halus dan kalem
const NOTES_CALM = {
  post: {
    title: "Ready to share your review?",
    message: "Your thoughts on \"{judul}\" will be visible to everyone. Take your time.",
    yes: "Yes, share it",
    no: "Not just yet"
  },
  delete: {
    title: "Would you like to remove this review?",
    message: "Your review of \"{judul}\" will be removed, and we won't be able to bring it back.",
    yes: "Yes, remove it",
    no: "Keep it"
  },
  unpin: {
    title: "Remove this recommendation?",
    message: "\"{judul}\" will leave this list. Its reviews will stay safe.",
    yes: "Yes, remove it",
    no: "Keep it"
  },
  logoutAll: {
    title: "Sign out from all devices?",
    message: "You will be signed out everywhere, including here. You are always welcome back.",
    yes: "Yes, sign me out",
    no: "Stay signed in"
  }
}

// Teks lain yang muncul lewat JavaScript.
// sharp = tema normal, calm = tema opposite. Biarin tulisan di dalam {...}
const TEXTS = {
  serverDown: {
    sharp: "The projector is down. Start the backend, then open http://localhost:8080",
    calm: "We can't reach the server right now. Please start the backend, then open http://localhost:8080"
  },
  unknownError: { sharp: "Something broke mid-scene. Try again.", calm: "Something didn't go as planned. Please try again." },
  sessionExpired: { sharp: "Your session rolled its credits. Login again.", calm: "You have been away for a while. Please login again." },
  fillEverything: { sharp: "Half a review is not a review. Fill in everything.", calm: "Almost there. Please complete the remaining fields." },
  searching: { sharp: "Checking the archives...", calm: "One moment, looking for your movie..." },
  noResults: { sharp: "Never heard of it. Check the spelling.", calm: "We couldn't find that one. Perhaps another spelling?" },
  pickMovie: { sharp: "Pick a movie from the list first.", calm: "Please choose a movie from the list first." },
  imageTooBig: { sharp: "Image too big. 10 MB max, this isn't IMAX.", calm: "This image is a little too large. Please keep it under 10 MB." },
  sending: { sharp: "Rolling...", calm: "Just a moment..." },
  submit: { sharp: "Submit", calm: "Share" },
  writeTitle: { sharp: "Write Your Review", calm: "Share Your Review" },
  editTitle: { sharp: "Rewrite Your Verdict", calm: "Revise Your Review" },
  save: { sharp: "Final cut", calm: "Save changes" },
  alreadyReviewed: { sharp: "You already heckled this one. Changing your mind?", calm: "You have already reviewed this movie. You are welcome to revise it here." },
  edit: { sharp: "Edit", calm: "Revise" },
  edited: { sharp: "edited", calm: "revised" },
  noReviews: { sharp: "No heckles yet. Suspiciously polite in here.", calm: "It is wonderfully quiet. Would you care to begin?" },
  byline: { sharp: "Heckled by {author} · {time}", calm: "With gratitude to {author} · {time}" },
  noRating: { sharp: "No stars yet", calm: "Not rated yet" },
  // Label sesuai jumlah bintang
  rating1: { sharp: "I want my evening back", calm: "Perhaps not for me" },
  rating2: { sharp: "Watched it on 2x speed", calm: "It had its moments" },
  rating3: { sharp: "Fine. Don't quote me", calm: "A pleasant evening" },
  rating4: { sharp: "Annoyingly good", calm: "Truly delightful" },
  rating5: { sharp: "Shut up and watch it", calm: "An absolute privilege" },
  readMore: { sharp: "Read More", calm: "Continue reading" },
  showLess: { sharp: "Show Less", calm: "Show less" },
  delete: { sharp: "Delete", calm: "Remove" },
  noMovies: { sharp: "The red carpet is empty. Embarrassing.", calm: "No movies here yet. They will arrive in their own time." },
  handPicked: { sharp: "Hand-picked by the boss", calm: "Recommended with care" },
  reviewers: { sharp: "Critics who had opinions: {count}", calm: "People who shared their thoughts: {count}" },
  topReview: { sharp: "Loudest applause", calm: "Most appreciated review" },
  noTopReview: { sharp: "No review worth clapping for yet.", calm: "No review has received a like yet." },
  unpin: { sharp: "Off the carpet", calm: "Remove from list" },
  profileSaved: { sharp: "Rewrite approved. Looking good.", calm: "Your changes are saved. Thank you." }
}

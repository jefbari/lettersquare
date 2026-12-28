// ============================================================
// ✏️  CUSTOM NOTES DI SINI
// Ganti teks di dalam tanda kutip, save, lalu refresh browser.
// {judul} otomatis diganti judul filmnya, {penulis} diganti nama penulis review.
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

  // Muncul sebelum admin hapus review orang lain
  deleteOther: {
    title: "Pull this review?",
    message: "{penulis}'s review of \"{judul}\" gets cut for good. No appeal.",
    yes: "Cut it",
    no: "Let it run"
  },

  // Muncul sebelum admin blokir akun. Review-nya tetap ada
  block: {
    title: "Throw {penulis} out?",
    message: "{penulis} gets kicked out right now and can't come back in. The old reviews stay.",
    yes: "Throw them out",
    no: "One more chance"
  },

  unblock: {
    title: "Let {penulis} back in?",
    message: "{penulis} can login and heckle again.",
    yes: "Let them in",
    no: "Keep them out"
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
  deleteOther: {
    title: "Would you like to remove this review?",
    message: "{penulis}'s review of \"{judul}\" will be removed, and we won't be able to bring it back.",
    yes: "Yes, remove it",
    no: "Keep it"
  },
  block: {
    title: "Suspend {penulis}?",
    message: "{penulis} will be signed out now and unable to return. Their reviews will remain.",
    yes: "Yes, suspend",
    no: "Not now"
  },
  unblock: {
    title: "Welcome {penulis} back?",
    message: "{penulis} will be able to login and share reviews again.",
    yes: "Yes, welcome back",
    no: "Not yet"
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
  uploadTooSlow: { sharp: "That upload outlasted the movie. Use a smaller photo or better Wi-Fi.", calm: "The upload took a little too long. Please try a smaller photo or a faster connection." },
  editTitle: { sharp: "Rewrite Your Verdict", calm: "Revise Your Review" },
  save: { sharp: "Final cut", calm: "Save changes" },
  edit: { sharp: "Edit", calm: "Revise" },
  edited: { sharp: "edited", calm: "revised" },
  noReviews: { sharp: "No heckles yet. Suspiciously polite in here.", calm: "It is wonderfully quiet. Would you care to begin?" },
  byline: { sharp: "Heckled by {author} · {time}", calm: "With gratitude to {author} · {time}" },
  author: { sharp: "Heckled by {author}", calm: "With gratitude to {author}" },
  // Beranda dan halaman film
  starWeek: { sharp: "Loudest heckle this week", calm: "This week's most appreciated words" },
  topQuote: { sharp: "Loudest applause", calm: "Most appreciated words" },
  freshQuote: { sharp: "Fresh heckle. No applause yet.", calm: "The latest words from a guest" },
  wholeQuote: { sharp: "Read the whole rant", calm: "Continue reading" },
  writeMovie: { sharp: "Heckle this movie", calm: "Kindly share your thoughts" },
  rewriteMovie: { sharp: "Rewrite your verdict", calm: "Revise your review" },
  spreadTitle: { sharp: "How the room split", calm: "How our guests felt" },
  reviewsTitle: { sharp: "Everyone's a critic", calm: "A few words from our guests" },
  sort_likes: { sharp: "Loudest first", calm: "Most appreciated first" },
  sort_newest: { sharp: "Freshest first", calm: "Most recent first" },
  more: { sharp: "More noise", calm: "A few more, if you please" },
  oneCritic: { sharp: "1 critic", calm: "1 guest" },
  manyCritics: { sharp: "{count} critics", calm: "{count} guests" },
  clap: { sharp: "Applause, {count}", calm: "Applause, {count}" },
  quipCount: { sharp: "{count}/120", calm: "{count}/120" },
  quipLong: { sharp: "{count}/120. The rest stays in the full rant.", calm: "{count}/120. The rest will remain in your full review." },
  noRating: { sharp: "No stars yet", calm: "Not rated yet" },
  // Label sesuai jumlah bintang
  rating1: { sharp: "I want my evening back", calm: "Perhaps not for me" },
  rating2: { sharp: "Watched it on 2x speed", calm: "It had its moments" },
  rating3: { sharp: "Fine. Don't quote me", calm: "A pleasant evening" },
  rating4: { sharp: "Annoyingly good", calm: "Truly delightful" },
  rating5: { sharp: "Shut up and watch it", calm: "An absolute privilege" },
  delete: { sharp: "Delete", calm: "Remove" },
  block: { sharp: "Ban critic", calm: "Suspend author" },
  unblock: { sharp: "Let back in", calm: "Reinstate author" },
  noMovies: { sharp: "The red carpet is empty. Embarrassing.", calm: "No movies here yet. They will arrive in their own time." },
  handPicked: { sharp: "Hand-picked by the boss", calm: "Recommended with care" },
  reviewers: { sharp: "Critics who had opinions: {count}", calm: "People who shared their thoughts: {count}" },
  topReview: { sharp: "Loudest applause", calm: "Most appreciated review" },
  noTopReview: { sharp: "No review worth clapping for yet.", calm: "No review has received applause yet." },
  unpin: { sharp: "Off the carpet", calm: "Remove from list" },
  profileSaved: { sharp: "Rewrite approved. Looking good.", calm: "Your changes are saved. Thank you." }
}

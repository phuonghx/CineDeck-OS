(() => {
  const view = document.getElementById('view')
  const options = [...document.querySelectorAll('[data-view]')]
  for (const button of options) {
    button.addEventListener('click', () => {
      for (const option of options) option.setAttribute('aria-pressed', String(option === button))
      view.src = button.dataset.thumb
      view.alt = button.dataset.title
      view.parentElement.href = button.dataset.full
      view.parentElement.dataset.slide = button.dataset.view
    })
  }

  const dialog = document.getElementById('gallery')
  if (!dialog.showModal) return // The image links still work in older browsers.
  const canvas = document.getElementById('canvas')
  const photo = document.getElementById('photo')
  const magnify = document.getElementById('magnify')
  const caption = document.getElementById('caption')
  const position = document.getElementById('position')
  const launcherSlide = id => {
    const link = document.querySelector('a[data-slide="' + id + '"]')
    return { id, src: link.href, title: link.querySelector('img').alt }
  }
  const slides = [
    launcherSlide('home'),
    ...options.map(({dataset}) => ({id: dataset.view, src: dataset.full, title: dataset.title})),
    launcherSlide('languages')
  ]
  let index = 0
  let zoomed = false

  function zoom(on, x = .5, y = .5) {
    zoomed = on
    canvas.classList.toggle('zoomed', on)
    magnify.setAttribute('aria-pressed', String(on))
    magnify.setAttribute('aria-label', on ? magnify.dataset.out : magnify.dataset.in)
    magnify.textContent = on ? '−' : '+'
    if (on) {
      canvas.scrollLeft = x * canvas.scrollWidth - canvas.clientWidth / 2
      canvas.scrollTop = y * canvas.scrollHeight - canvas.clientHeight / 2
    }
  }
  function show(i) {
    index = (i + slides.length) % slides.length
    const slide = slides[index]
    zoom(false)
    photo.classList.toggle('portrait', slide.id !== 'home' && slide.id !== 'languages')
    photo.src = slide.src
    photo.alt = caption.textContent = slide.title
    position.textContent = (index + 1) + ' / ' + slides.length
  }
  document.querySelectorAll('a[data-slide]').forEach(link => {
    link.addEventListener('click', event => {
      if (event.ctrlKey || event.metaKey || event.shiftKey || event.altKey) return
      event.preventDefault()
      show(slides.findIndex(s => s.id === link.dataset.slide))
      dialog.showModal()
    })
  })
  document.getElementById('dismiss').onclick = () => dialog.close()
  document.getElementById('prev').onclick = () => show(index - 1)
  document.getElementById('next').onclick = () => show(index + 1)
  magnify.onclick = () => zoom(!zoomed)
  photo.onclick = event => {
    const bounds = photo.getBoundingClientRect()
    zoom(!zoomed, (event.clientX - bounds.left) / bounds.width, (event.clientY - bounds.top) / bounds.height)
  }
  dialog.onclick = event => {
    if (event.target === dialog || event.target === canvas) dialog.close()
  }
  dialog.onkeydown = event => {
    if (event.key === 'ArrowLeft' || event.key === 'ArrowRight') {
      event.preventDefault()
      show(index + (event.key === 'ArrowLeft' ? -1 : 1))
    }
  }
  let start
  canvas.addEventListener('touchstart', event => {
    start = !zoomed && event.touches.length === 1 ? event.touches[0] : null
  }, {passive: true})
  canvas.addEventListener('touchend', event => {
    if (!start) return
    const dx = event.changedTouches[0].clientX - start.clientX
    const dy = event.changedTouches[0].clientY - start.clientY
    start = null
    if (Math.abs(dx) > 48 && Math.abs(dx) > 1.5 * Math.abs(dy)) {
      if (event.cancelable) event.preventDefault()
      show(index + (dx < 0 ? 1 : -1))
    }
  }, {passive: false})
})()

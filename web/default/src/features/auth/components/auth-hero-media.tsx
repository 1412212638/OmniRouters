import { useState } from 'react'

import { useMediaQuery } from '@/hooks/use-media-query'

const defaultAuthHeroImage =
  'https://cos.frostai.cn/omnirouters/login_en.webp'

export function AuthHeroMedia({ url }: { url?: string }) {
  const visible = useMediaQuery('(min-width: 768px)')
  const reduceMotion = useMediaQuery('(prefers-reduced-motion: reduce)')
  const [attempt, setAttempt] = useState(0)
  if (!visible) return null

  const imageProps = { alt: '', className: 'auth-login-hero-image' }
  if (!url || attempt >= 2) {
    return <img {...imageProps} src={defaultAuthHeroImage} />
  }

  // Extensionless CDN links can serve either type. Let the browser's decoder
  // try the other element on failure, without requiring CORS or a HEAD request.
  const videoFirst = /\.(mp4|webm|mov|m4v|ogv|ogg)$/i.test(
    url.split(/[?#]/, 1)[0]
  )
  const onError = () => setAttempt(attempt + 1)
  if (attempt === (videoFirst ? 0 : 1)) {
    return (
      <video
        key={reduceMotion ? 'still' : 'playing'}
        src={url}
        aria-hidden
        className={imageProps.className}
        autoPlay={!reduceMotion}
        muted
        loop
        playsInline
        preload='metadata'
        onError={onError}
      />
    )
  }
  return <img {...imageProps} src={url} onError={onError} />
}

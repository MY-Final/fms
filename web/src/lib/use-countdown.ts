import { useEffect, useRef, useState } from "react"

export function useCountdown(initial = 0) {
  const [seconds, setSeconds] = useState(initial)
  const timer = useRef<number | null>(null)

  useEffect(() => {
    if (seconds <= 0) {
      if (timer.current) window.clearInterval(timer.current)
      return
    }
    timer.current = window.setInterval(() => setSeconds((value) => Math.max(0, value - 1)), 1000)
    return () => {
      if (timer.current) window.clearInterval(timer.current)
    }
  }, [seconds > 0])

  return {
    seconds,
    active: seconds > 0,
    start: (value = 60) => setSeconds(value),
  }
}

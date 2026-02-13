import { type RefObject, useEffect, useState } from 'react'

type ChartSize = {
  width: number
  height: number
}

const readElementSize = (node: HTMLElement | null): ChartSize => {
  if (!node) return { width: 0, height: 0 }
  const rect = node.getBoundingClientRect()
  return {
    width: Math.max(Math.floor(rect.width), 0),
    height: Math.max(Math.floor(rect.height), 0),
  }
}

const useChartSize = <T extends HTMLElement>(ref: RefObject<T | null>) => {
  const [size, setSize] = useState<ChartSize>({ width: 0, height: 0 })

  useEffect(() => {
    const node = ref.current
    if (!node) return

    const update = () => {
      const next = readElementSize(node)
      setSize((prev) => (prev.width === next.width && prev.height === next.height ? prev : next))
    }

    update()
    const frameId = window.requestAnimationFrame(update)
    const observer = typeof ResizeObserver !== 'undefined' ? new ResizeObserver(update) : null
    observer?.observe(node)
    window.addEventListener('resize', update)

    return () => {
      window.cancelAnimationFrame(frameId)
      observer?.disconnect()
      window.removeEventListener('resize', update)
    }
  }, [ref])

  return size
}

export default useChartSize

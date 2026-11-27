import { BrandMark } from "@/components/layout/brand-mark"

export function SplashScreen({ label = "正在加载工作台…" }: { label?: string }) {
  return (
    <div className="flex min-h-dvh flex-col items-center justify-center gap-4 bg-background">
      <BrandMark />
      <div className="flex items-center gap-2 text-[12px] text-muted-foreground">
        <span className="size-1.5 animate-pulse rounded-full bg-primary" />
        {label}
      </div>
    </div>
  )
}

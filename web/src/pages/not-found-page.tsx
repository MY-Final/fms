import { Link } from "react-router-dom"

import { Button } from "@/components/ui/button"
import { BrandMark } from "@/components/layout/brand-mark"

export function NotFoundPage() {
  return (
    <div className="flex min-h-[70dvh] flex-col items-center justify-center text-center">
      <BrandMark />
      <div className="mt-8 text-[64px] font-semibold leading-none tracking-tight text-primary/20">404</div>
      <div className="mt-3 text-lg font-semibold text-foreground">页面不存在</div>
      <p className="mt-1 max-w-sm text-[13px] text-muted-foreground">
        你访问的地址可能已经移动，或者链接输入有误。
      </p>
      <Button asChild className="mt-6">
        <Link to="/overview">返回概览看板</Link>
      </Button>
    </div>
  )
}

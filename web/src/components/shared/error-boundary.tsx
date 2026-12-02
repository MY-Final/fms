import { Component, type ErrorInfo, type ReactNode } from "react"
import { AlertTriangle, RefreshCw } from "lucide-react"

import { Button } from "@/components/ui/button"

export class ErrorBoundary extends Component<{ children: ReactNode }, { hasError: boolean }> {
  state = { hasError: false }

  static getDerivedStateFromError() {
    return { hasError: true }
  }

  componentDidCatch(error: Error, info: ErrorInfo) {
    console.error("FMS render error", error, info)
  }

  private reload = () => {
    window.location.reload()
  }

  render() {
    if (this.state.hasError) {
      return (
        <div className="flex min-h-dvh flex-col items-center justify-center gap-4 bg-background px-6 text-center">
          <div className="rounded-full bg-destructive/10 p-4 text-destructive">
            <AlertTriangle className="size-6" />
          </div>
          <div className="space-y-1">
            <h1 className="text-lg font-semibold text-foreground">页面暂时无法显示</h1>
            <p className="text-sm text-muted-foreground">发生了意外错误，请刷新页面重试。</p>
          </div>
          <Button variant="outline" size="sm" onClick={this.reload}>
            <RefreshCw /> 刷新页面
          </Button>
        </div>
      )
    }
    return this.props.children
  }
}

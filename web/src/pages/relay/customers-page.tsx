import { useMemo, useState } from "react"
import { useQuery, useQueryClient } from "@tanstack/react-query"
import { useNavigate } from "react-router-dom"
import { CircleDollarSign, Coins, Crown, ExternalLink, SearchX, UserRound, Users } from "lucide-react"

import { fetchRelayCustomers, fetchSiteRevenuePage, fetchSiteRevenueSites } from "@/api/relay"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card } from "@/components/ui/card"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { Skeleton } from "@/components/ui/skeleton"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { EmptyState } from "@/components/shared/empty-state"
import { MobileCard, MobileList } from "@/components/shared/mobile-card"
import { PageHeader } from "@/components/shared/page-header"
import { QueryErrorState } from "@/components/shared/query-error-state"
import { SearchInput } from "@/components/shared/search-input"
import { SummaryStrip } from "@/components/shared/summary-strip"
import { TablePagination } from "@/components/shared/table-pagination"
import { CustomerProfileDialog } from "@/pages/relay/customer-profile-dialog"
import { PlatformBadge } from "@/pages/relay/relay-visuals"
import { relayStatusTone } from "@/lib/badges"
import { revenueStatusLabels } from "@/lib/constants"
import { formatDateTime, formatMoney } from "@/lib/format"
import { invalidateRelayData } from "@/lib/relay-cache"
import { useDebouncedValue } from "@/lib/use-debounced-value"
import { cn } from "@/lib/utils"
import type { CustomerVO } from "@/types/relay"

function customerTier(totalAmount: number) {
  if (totalAmount >= 1000) {
    return {
      label: "核心",
      variant: "violet" as const,
      amountClass: "font-semibold text-violet-600 dark:text-violet-400",
      rowClass: "bg-violet-500/[0.03] hover:bg-violet-500/[0.06]",
      crown: true,
    }
  }
  if (totalAmount >= 300) {
    return {
      label: "大客户",
      variant: "warning" as const,
      amountClass: "font-semibold text-amber-600 dark:text-amber-400",
      rowClass: "bg-amber-500/[0.025] hover:bg-amber-500/[0.055]",
      crown: false,
    }
  }
  if (totalAmount >= 100) {
    return {
      label: "优质",
      variant: "info" as const,
      amountClass: "font-medium text-sky-600 dark:text-sky-400",
      rowClass: "",
      crown: false,
    }
  }
  return null
}

export function CustomersPage() {
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const [keyword, setKeyword] = useState("")
  const debouncedKeyword = useDebouncedValue(keyword, 300)
  const [siteName, setSiteName] = useState("")
  const [onlyWithPending, setOnlyWithPending] = useState(false)
  const [tag, setTag] = useState("")
  const [profileOpen, setProfileOpen] = useState(false)
  const [profileCustomer, setProfileCustomer] = useState<CustomerVO | null>(null)
  const [revenuesCustomer, setRevenuesCustomer] = useState<CustomerVO | null>(null)
  const [page, setPage] = useState(1)
  const [size, setSize] = useState(20)

  const sitesQuery = useQuery({ queryKey: ["relay-revenue-sites"], queryFn: fetchSiteRevenueSites })
  const sites = sitesQuery.data ?? []

  const customersQuery = useQuery({
    queryKey: ["relay-customers", page, size, debouncedKeyword, siteName, onlyWithPending, tag],
    queryFn: () =>
      fetchRelayCustomers({
        current: page,
        size,
        keyword: debouncedKeyword || undefined,
        siteName: siteName || undefined,
        onlyWithPending: onlyWithPending || undefined,
        tag: tag || undefined,
      }),
    placeholderData: (previous) => previous,
  })

  const data = customersQuery.data
  const customers = data?.customers ?? []
  const hasFilter = Boolean(keyword || siteName || onlyWithPending || tag)

  const summary = useMemo(
    () => [
      {
        label: "客户总数",
        value: data?.customerCount ?? 0,
        hint: "按客户名去重",
        icon: Users,
      },
      {
        label: "活跃客户",
        value: data?.activeCount ?? 0,
        hint: "近 30 天有下单",
        icon: UserRound,
        tone: "success" as const,
      },
      {
        label: "沉默客户",
        value: data?.silentCount ?? 0,
        hint: "超过 30 天没下单",
        icon: UserRound,
        tone: (data?.silentCount ?? 0) > 0 ? ("warning" as const) : ("default" as const),
      },
      {
        label: "待收款",
        value: formatMoney(data?.totalPending ?? 0),
        hint: "状态为待支付的收入",
        icon: Coins,
        tone: Number(data?.totalPending ?? 0) > 0 ? ("warning" as const) : ("default" as const),
      },
    ],
    [data],
  )

  const openRevenues = (customer: CustomerVO) => {
    setRevenuesCustomer(customer)
  }

  const customerRevenuesQuery = useQuery({
    queryKey: ["relay-customer-revenues", revenuesCustomer?.customerName],
    queryFn: () =>
      fetchSiteRevenuePage({
        current: 1,
        size: 50,
        customerName: revenuesCustomer?.customerName,
      }),
    enabled: Boolean(revenuesCustomer),
  })

  return (
    <div className="grid gap-5">
      <PageHeader
        title="客户台账"
        description="按客户聚合站点收入与签到奖励，看清谁在持续买、谁沉默了、谁还没付款。"
      />

      <SummaryStrip loading={customersQuery.isLoading} items={summary} />

      {!customersQuery.isLoading && data && (
        <div className="flex flex-wrap items-center gap-2 text-[12px] text-muted-foreground">
          <span className="rounded-lg border border-border bg-card px-3 py-1.5">
            近 30 天新增 <b className="num text-foreground">{data.newCustomers30d}</b> 位 · 复购率{" "}
            <b className="num text-foreground">{data.repeatRate}%</b>（{data.recentCustomers} 位下单）
            {data.silent60d > 0 && (
              <>
                {" "}
                · 沉默 60 天+ <b className="num text-amber-600">{data.silent60d}</b> 位
              </>
            )}
          </span>
        </div>
      )}

      {customersQuery.isError && (
        <QueryErrorState compact title="客户台账加载失败" onRetry={() => void customersQuery.refetch()} />
      )}

      <div className="flex flex-wrap items-center gap-2">
        <SearchInput
          value={keyword}
          onChange={(value) => {
            setKeyword(value)
            setPage(1)
          }}
          placeholder="搜索客户名…"
          className="w-full sm:w-[260px]"
        />
        <Select
          value={siteName || "all"}
          onValueChange={(value) => {
            setSiteName(value === "all" ? "" : value)
            setPage(1)
          }}
        >
          <SelectTrigger className="w-[160px]">
            <SelectValue placeholder="全部站点" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="all">全部站点</SelectItem>
            {sites.map((site) => (
              <SelectItem key={site} value={site}>
                {site}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
        <Button
          variant={onlyWithPending ? "default" : "outline"}
          size="sm"
          onClick={() => {
            setOnlyWithPending((prev) => !prev)
            setPage(1)
          }}
        >
          <CircleDollarSign /> 只看待收款
        </Button>
        {(data?.tags?.length ?? 0) > 0 && (
          <Select
            value={tag || "all"}
            onValueChange={(value) => {
              setTag(value === "all" ? "" : value)
              setPage(1)
            }}
          >
            <SelectTrigger className="w-[140px]">
              <SelectValue placeholder="全部标签" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="all">全部标签</SelectItem>
              {data?.tags.map((item) => (
                <SelectItem key={item} value={item}>
                  {item}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        )}
        {hasFilter && (
          <Button
            variant="ghost"
            size="sm"
            onClick={() => {
              setKeyword("")
              setSiteName("")
              setOnlyWithPending(false)
              setTag("")
              setPage(1)
            }}
          >
            <SearchX /> 清空
          </Button>
        )}
      </div>

      <Card className="gap-0 py-0">
        {customersQuery.isLoading ? (
          <div className="grid gap-2 p-4">
            {Array.from({ length: 6 }).map((_, index) => (
              <Skeleton key={index} className="h-11 w-full" />
            ))}
          </div>
        ) : customersQuery.isError && !customersQuery.data ? (
          <QueryErrorState title="客户台账加载失败" onRetry={() => void customersQuery.refetch()} />
        ) : customers.length === 0 ? (
          <EmptyState
            icon={Users}
            title={hasFilter ? "没有匹配的客户" : "还没有客户数据"}
            description={
              hasFilter
                ? "调整搜索或站点筛选再试试。"
                : "站点收入里填写客户名后，这里会自动聚合出客户台账。"
            }
          />
        ) : (
          <>
            <Table className="hidden md:table">
              <TableHeader>
                <TableRow className="hover:bg-transparent">
                  <TableHead className="pl-4">客户</TableHead>
                  <TableHead>站点</TableHead>
                  <TableHead className="text-right">累计实收</TableHead>
                  <TableHead className="text-right">订单数</TableHead>
                  <TableHead className="text-right">客单价</TableHead>
                  <TableHead>最近下单</TableHead>
                  <TableHead className="text-right">待收款</TableHead>
                  <TableHead className="text-right">签到</TableHead>
                  <TableHead className="w-20 pr-4 text-right">操作</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {customers.map((customer) => {
                  const tier = customerTier(Number(customer.totalAmount) || 0)
                  return (
                  <TableRow
                    key={customer.customerName}
                    className={cn("cursor-pointer", tier?.rowClass)}
                    onClick={() => openRevenues(customer)}
                  >
                    <TableCell className="pl-4">
                      <div className="flex items-center gap-1.5">
                        <span className="text-[13px] font-medium">{customer.customerName}</span>
                        {tier && (
                          <Badge variant={tier.variant} className="h-4 px-1.5 text-[10px]">
                            {tier.crown && <Crown className="size-2.5" />}
                            {tier.label}
                          </Badge>
                        )}
                        {customer.aliases.length > 0 && (
                          <span className="text-[10px] text-muted-foreground">
                            +{customer.aliases.length} 别名
                          </span>
                        )}
                      </div>
                      <div className="mt-0.5 flex flex-wrap items-center gap-1 text-[10px] text-muted-foreground">
                        <span>首次 {customer.firstOrderAt ? formatDateTime(customer.firstOrderAt) : "—"}</span>
                        {customer.tags.map((item) => (
                          <Badge key={item} variant="info">
                            {item}
                          </Badge>
                        ))}
                      </div>
                    </TableCell>
                    <TableCell>
                      <div className="flex flex-wrap gap-1">
                        {customer.siteNames.map((site) => (
                          <PlatformBadge key={site} platform={site} />
                        ))}
                      </div>
                    </TableCell>
                    <TableCell className={cn("num text-right font-medium", tier?.amountClass)}>
                      {formatMoney(customer.totalAmount)}
                    </TableCell>
                    <TableCell className="num text-right">{customer.revenueCount}</TableCell>
                    <TableCell className="num text-right text-muted-foreground">
                      {formatMoney(customer.avgAmount)}
                    </TableCell>
                    <TableCell>
                      <div className="text-[12px]">
                        {customer.lastOrderAt ? formatDateTime(customer.lastOrderAt) : "—"}
                      </div>
                      <div
                        className={cn(
                          "mt-0.5 text-[10px]",
                          customer.silentDays <= 0
                            ? "font-medium text-emerald-600 dark:text-emerald-400"
                            : customer.silentDays <= 7
                              ? "text-sky-600 dark:text-sky-400"
                              : customer.silentDays > 30
                                ? "text-amber-600 dark:text-amber-400"
                                : "text-muted-foreground",
                        )}
                      >
                        {customer.silentDays <= 0
                          ? "今天有单"
                          : customer.silentDays > 30
                            ? `已沉默 ${customer.silentDays} 天`
                            : `${customer.silentDays} 天前`}
                      </div>
                    </TableCell>
                    <TableCell className="num text-right">
                      {customer.pendingAmount > 0 ? (
                        <Badge variant="warning">
                          {formatMoney(customer.pendingAmount)} · {customer.pendingCount} 笔
                        </Badge>
                      ) : (
                        <span className="text-[11px] text-muted-foreground">—</span>
                      )}
                    </TableCell>
                    <TableCell className="num text-right text-muted-foreground">
                      {customer.checkinTimes > 0
                        ? `${customer.checkinTimes} 次 · ${customer.checkinQuota} ${customer.checkinCurrency ?? ""}`
                        : "—"}
                    </TableCell>
                    <TableCell className="pr-4 text-right">
                      <div className="flex items-center justify-end gap-1">
                        <Button
                          variant="ghost"
                          size="sm"
                          onClick={(event) => {
                            event.stopPropagation()
                            setProfileCustomer(customer)
                            setProfileOpen(true)
                          }}
                        >
                          档案
                        </Button>
                        <Button
                          variant="ghost"
                          size="sm"
                          onClick={(event) => {
                            event.stopPropagation()
                            openRevenues(customer)
                          }}
                        >
                          流水
                        </Button>
                      </div>
                    </TableCell>
                  </TableRow>
                  )
                })}
              </TableBody>
            </Table>
            <MobileList>
              {customers.map((customer) => (
                <MobileCard
                  key={customer.customerName}
                  title={customer.customerName}
                  subtitle={
                    customer.aliases.length > 0
                      ? `别名：${customer.aliases.join("、")}`
                      : customer.firstOrderAt
                        ? `首次 ${formatDateTime(customer.firstOrderAt)}`
                        : undefined
                  }
                  badges={customer.tags.map((item) => (
                    <Badge key={item} variant="info">
                      {item}
                    </Badge>
                  ))}
                  fields={[
                    { label: "累计实收", value: formatMoney(customer.totalAmount), emphasis: true },
                    { label: "订单数", value: customer.revenueCount },
                    { label: "客单价", value: formatMoney(customer.avgAmount) },
                    {
                      label: "最近下单",
                      value: customer.lastOrderAt
                        ? `${formatDateTime(customer.lastOrderAt)} · ${customer.silentDays > 30 ? `沉默 ${customer.silentDays} 天` : `${customer.silentDays} 天前`}`
                        : "—",
                    },
                  ]}
                  footer={
                    <>
                      {customer.pendingAmount > 0 ? (
                        <Badge variant="warning">
                          待收 {formatMoney(customer.pendingAmount)} · {customer.pendingCount} 笔
                        </Badge>
                      ) : (
                        <span className="text-[10px] text-muted-foreground">
                          {customer.siteNames.join(" · ")}
                        </span>
                      )}
                      <div className="flex items-center gap-1">
                        <Button
                          variant="ghost"
                          size="sm"
                          onClick={() => {
                            setProfileCustomer(customer)
                            setProfileOpen(true)
                          }}
                        >
                          档案
                        </Button>
                        <Button variant="ghost" size="sm" onClick={() => openRevenues(customer)}>
                          流水
                        </Button>
                      </div>
                    </>
                  }
                />
              ))}
            </MobileList>
            <TablePagination
              total={data?.total ?? 0}
              current={data?.current ?? page}
              size={data?.size ?? size}
              pages={Math.max(1, Math.ceil((data?.total ?? 0) / (data?.size ?? size)))}
              onPageChange={setPage}
              onSizeChange={(next) => {
                setSize(next)
                setPage(1)
              }}
            />
          </>
        )}
      </Card>

      <CustomerProfileDialog
        open={profileOpen}
        onOpenChange={setProfileOpen}
        customer={profileCustomer}
        onSaved={() => void invalidateRelayData(queryClient)}
      />

      <Dialog open={Boolean(revenuesCustomer)} onOpenChange={(open) => !open && setRevenuesCustomer(null)}>
        <DialogContent className="sm:max-w-4xl">
          {revenuesCustomer && (
            <>
              <DialogHeader>
                <DialogTitle className="flex items-center gap-2">
                  <span>{revenuesCustomer.customerName}</span>
                  <Badge variant="muted" className="num">
                    {customerRevenuesQuery.data?.total ?? revenuesCustomer.revenueCount} 笔订单
                  </Badge>
                </DialogTitle>
                <DialogDescription className="flex flex-wrap items-center gap-x-4 gap-y-1 pt-0.5 text-[12px]">
                  <span>累计实付：<strong className="num text-foreground">{formatMoney(revenuesCustomer.totalAmount)}</strong></span>
                  <span>订单数：<strong className="num text-foreground">{revenuesCustomer.revenueCount}</strong></span>
                  {Number(revenuesCustomer.pendingAmount) > 0 && (
                    <span>待收款：<strong className="num text-amber-600">{formatMoney(revenuesCustomer.pendingAmount)}</strong></span>
                  )}
                </DialogDescription>
              </DialogHeader>

              <div className="scrollbar-thin max-h-[60dvh] overflow-y-auto rounded-lg border border-border">
                {customerRevenuesQuery.isLoading ? (
                  <div className="grid gap-2 p-4">
                    {Array.from({ length: 5 }).map((_, idx) => (
                      <Skeleton key={idx} className="h-9 w-full" />
                    ))}
                  </div>
                ) : (customerRevenuesQuery.data?.records ?? []).length === 0 ? (
                  <EmptyState
                    icon={CircleDollarSign}
                    title="暂无消费流水"
                    description="该客户名下暂无站点收入记录。"
                    className="py-10"
                  />
                ) : (
                  <Table>
                    <TableHeader>
                      <TableRow className="hover:bg-transparent">
                        <TableHead className="pl-4">站点</TableHead>
                        <TableHead>下单时间</TableHead>
                        <TableHead className="text-right">实付金额</TableHead>
                        <TableHead className="text-right">状态</TableHead>
                        <TableHead className="pr-4">备注</TableHead>
                      </TableRow>
                    </TableHeader>
                    <TableBody>
                      {(customerRevenuesQuery.data?.records ?? []).map((item) => (
                        <TableRow key={item.id}>
                          <TableCell className="pl-4">
                            <PlatformBadge platform={item.siteName} />
                          </TableCell>
                          <TableCell className="num text-[12px] text-muted-foreground">
                            {formatDateTime(item.receivedTime)}
                          </TableCell>
                          <TableCell className="num text-right font-semibold">
                            {formatMoney(item.amount)}
                          </TableCell>
                          <TableCell className="text-right">
                            <Badge variant={relayStatusTone(item.status)}>
                              {revenueStatusLabels[item.status] ?? item.status}
                            </Badge>
                          </TableCell>
                          <TableCell
                            className="pr-4 text-[12px] leading-5 whitespace-normal break-words text-muted-foreground"
                            title={item.remark ?? undefined}
                          >
                            {item.remark || "—"}
                          </TableCell>
                        </TableRow>
                      ))}
                    </TableBody>
                  </Table>
                )}
              </div>

              <DialogFooter className="gap-2 sm:justify-between">
                <Button
                  variant="outline"
                  size="sm"
                  onClick={() => {
                    const name = revenuesCustomer.customerName
                    setRevenuesCustomer(null)
                    navigate(`/relay/revenues?customer=${encodeURIComponent(name)}`, {
                      state: { from: { label: "客户台账", to: "/relay/customers" } },
                    })
                  }}
                >
                  <ExternalLink className="size-3.5" /> 前往站点收入页
                </Button>
                <Button size="sm" onClick={() => setRevenuesCustomer(null)}>
                  关闭
                </Button>
              </DialogFooter>
            </>
          )}
        </DialogContent>
      </Dialog>
    </div>
  )
}

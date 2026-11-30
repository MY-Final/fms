import { useMemo, useState } from "react"
import { useQuery, useQueryClient } from "@tanstack/react-query"
import { useNavigate } from "react-router-dom"
import { CircleDollarSign, Coins, SearchX, UserRound, Users } from "lucide-react"

import { fetchRelayCustomers, fetchSiteRevenueSites } from "@/api/relay"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card } from "@/components/ui/card"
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
import { PageHeader } from "@/components/shared/page-header"
import { SearchInput } from "@/components/shared/search-input"
import { SummaryStrip } from "@/components/shared/summary-strip"
import { TablePagination } from "@/components/shared/table-pagination"
import { CustomerProfileDialog } from "@/pages/relay/customer-profile-dialog"
import { formatDateTime, formatMoney } from "@/lib/format"
import { useDebouncedValue } from "@/lib/use-debounced-value"
import type { CustomerVO } from "@/types/relay"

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
    navigate(`/relay/revenues?customer=${encodeURIComponent(customer.customerName)}`)
  }

  return (
    <div className="grid gap-5">
      <PageHeader
        title="客户台账"
        description="按客户聚合站点收入与签到奖励，看清谁在持续买、谁沉默了、谁还没付款。"
      />

      <SummaryStrip loading={customersQuery.isLoading} items={summary} />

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
            <Table>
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
                {customers.map((customer) => (
                  <TableRow
                    key={customer.customerName}
                    className="cursor-pointer"
                    onClick={() => openRevenues(customer)}
                  >
                    <TableCell className="pl-4">
                      <div className="flex items-center gap-1.5">
                        <span className="text-[13px] font-medium">{customer.customerName}</span>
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
                          <Badge key={site} variant="muted">
                            {site}
                          </Badge>
                        ))}
                      </div>
                    </TableCell>
                    <TableCell className="num text-right font-medium">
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
                      <div className="mt-0.5 text-[10px] text-muted-foreground">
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
                ))}
              </TableBody>
            </Table>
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
        onSaved={() => void queryClient.invalidateQueries({ queryKey: ["relay-customers"] })}
      />
    </div>
  )
}

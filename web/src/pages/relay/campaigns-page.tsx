import { useQuery } from "@tanstack/react-query"
import { useNavigate } from "react-router-dom"
import { Megaphone, ReceiptText, TrendingUp, Users } from "lucide-react"

import { fetchRelayCampaigns, fetchSiteRevenueStats } from "@/api/relay"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card } from "@/components/ui/card"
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
import { SummaryStrip } from "@/components/shared/summary-strip"
import { formatDate, formatMoney } from "@/lib/format"

export function CampaignsPage() {
  const navigate = useNavigate()
  const campaignsQuery = useQuery({ queryKey: ["relay-campaigns"], queryFn: fetchRelayCampaigns })
  const statsQuery = useQuery({ queryKey: ["relay-revenue-stats"], queryFn: fetchSiteRevenueStats })

  const data = campaignsQuery.data
  const items = data?.items ?? []
  const totalRevenue = Number(statsQuery.data?.totalAmount ?? 0)
  const share = (amount: number) =>
    totalRevenue > 0 ? `${Math.round((amount / totalRevenue) * 1000) / 10}%` : "—"

  return (
    <div className="grid gap-5">
      <PageHeader
        title="活动效果"
        description="按活动批次统计收入，活动结束后可以直接算参与人数、客单价与收入占比。"
        actions={
          <Button variant="outline" size="sm" onClick={() => navigate("/relay/revenues")}>
            <ReceiptText /> 去站点收入打标
          </Button>
        }
      />

      {(campaignsQuery.isError || statsQuery.isError) && (
        <QueryErrorState
          compact
          title={campaignsQuery.isError ? "活动数据加载失败" : "收入统计加载失败"}
          onRetry={() => {
            if (campaignsQuery.isError) void campaignsQuery.refetch()
            if (statsQuery.isError) void statsQuery.refetch()
          }}
        />
      )}

      <SummaryStrip
        loading={campaignsQuery.isLoading}
        items={[
          { label: "活动数", value: items.length, hint: "有打标的活动批次", icon: Megaphone },
          {
            label: "活动实收",
            value: formatMoney(data?.totalAmount ?? 0),
            hint: totalRevenue > 0 ? `占总收入 ${share(Number(data?.totalAmount ?? 0))}` : "暂无收入数据",
            icon: TrendingUp,
          },
          { label: "活动订单", value: data?.totalOrders ?? 0, hint: "带活动批次的已收款订单", icon: ReceiptText },
          {
            label: "活动客单价",
            value:
              (data?.totalOrders ?? 0) > 0
                ? formatMoney(Number(data?.totalAmount ?? 0) / Number(data?.totalOrders))
                : "—",
            hint: "活动收入 ÷ 活动订单",
            icon: Users,
          },
        ]}
      />

      <Card className="gap-0 py-0">
        {campaignsQuery.isLoading ? (
          <div className="grid gap-2 p-4">
            {Array.from({ length: 4 }).map((_, index) => (
              <Skeleton key={index} className="h-11 w-full" />
            ))}
          </div>
        ) : campaignsQuery.isError && !campaignsQuery.data ? (
          <QueryErrorState title="活动数据加载失败" onRetry={() => void campaignsQuery.refetch()} />
        ) : items.length === 0 ? (
          <EmptyState
            icon={Megaphone}
            title="还没有活动数据"
            description="登记收入或在收入详情里填写「活动批次」，这里就会自动汇总活动效果。"
            action={
              <Button size="sm" onClick={() => navigate("/relay/revenues")}>
                去站点收入
              </Button>
            }
          />
        ) : (
          <>
            <Table className="hidden md:table">
              <TableHeader>
                <TableRow className="hover:bg-transparent">
                  <TableHead className="pl-4">活动批次</TableHead>
                  <TableHead>时间范围</TableHead>
                  <TableHead className="text-right">订单数</TableHead>
                  <TableHead className="text-right">实收</TableHead>
                  <TableHead className="text-right">客户数</TableHead>
                  <TableHead className="text-right">客单价</TableHead>
                  <TableHead className="pr-4 text-right">收入占比</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {items.map((item) => (
                  <TableRow
                    key={item.campaign}
                    className="cursor-pointer"
                    onClick={() => navigate(`/relay/revenues?campaign=${encodeURIComponent(item.campaign)}`)}
                  >
                    <TableCell className="pl-4">
                      <Badge variant="info">{item.campaign}</Badge>
                    </TableCell>
                    <TableCell className="text-[12px] text-muted-foreground">
                      {item.firstAt ? formatDate(item.firstAt) : "—"} ~ {item.lastAt ? formatDate(item.lastAt) : "—"}
                    </TableCell>
                    <TableCell className="num text-right">{item.orders}</TableCell>
                    <TableCell className="num text-right font-medium">{formatMoney(item.amount)}</TableCell>
                    <TableCell className="num text-right">{item.customers}</TableCell>
                    <TableCell className="num text-right text-muted-foreground">
                      {formatMoney(item.avgAmount)}
                    </TableCell>
                    <TableCell className="num pr-4 text-right">{share(Number(item.amount))}</TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>

            <MobileList>
              {items.map((item) => (
                <MobileCard
                  key={item.campaign}
                  title={<Badge variant="info">{item.campaign}</Badge>}
                  subtitle={`${item.firstAt ? formatDate(item.firstAt) : "—"} ~ ${item.lastAt ? formatDate(item.lastAt) : "—"}`}
                  fields={[
                    { label: "实收", value: formatMoney(item.amount), emphasis: true },
                    { label: "订单数", value: item.orders },
                    { label: "客户数", value: item.customers },
                    { label: "客单价", value: formatMoney(item.avgAmount) },
                  ]}
                  footer={
                    <span className="text-[11px] text-muted-foreground">
                      占总收入 {share(Number(item.amount))}
                    </span>
                  }
                  onClick={() => navigate(`/relay/revenues?campaign=${encodeURIComponent(item.campaign)}`)}
                />
              ))}
            </MobileList>
          </>
        )}
      </Card>
    </div>
  )
}

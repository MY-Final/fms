import { useEffect, useMemo, useState } from "react"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { Activity, Plus, Ruler, Scale, Target, Trash2, TrendingDown } from "lucide-react"
import {
  Area,
  AreaChart,
  CartesianGrid,
  ReferenceLine,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from "recharts"
import { toast } from "sonner"

import {
  createMedicalBodyLog,
  deleteMedicalBodyLog,
  getMedicalBodyOverview,
  listMedicalMembers,
  upsertMedicalBodyGoal,
  type MedicalBodyGoalPayload,
  type MedicalBodyLogPayload,
} from "@/api/medical"
import { useConfirm } from "@/components/shared/confirm-dialog"
import { DatePicker } from "@/components/shared/date-picker"
import { EmptyState } from "@/components/shared/empty-state"
import { PageHeader } from "@/components/shared/page-header"
import { QueryErrorState } from "@/components/shared/query-error-state"
import { SummaryStrip } from "@/components/shared/summary-strip"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Dialog, DialogContent, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table"
import { Textarea } from "@/components/ui/textarea"
import { useAuth } from "@/lib/auth"

const todayStr = () => new Date().toISOString().slice(0, 10)

export function BodyMetricsPage() {
  const { hasPermission } = useAuth()
  const confirm = useConfirm()
  const queryClient = useQueryClient()

  const canAdd = hasPermission("medical:body:add")
  const canEdit = hasPermission("medical:body:edit")
  const canDelete = hasPermission("medical:body:delete")

  const membersQuery = useQuery({
    queryKey: ["medical", "members"],
    queryFn: listMedicalMembers,
  })
  const { data: members = [], isLoading: membersLoading } = membersQuery

  const [memberId, setMemberId] = useState("")
  useEffect(() => {
    if (!memberId && members.length > 0) {
      setMemberId(members[0].id)
    }
  }, [memberId, members])

  const overviewQuery = useQuery({
    queryKey: ["medical", "body", memberId],
    queryFn: () => getMedicalBodyOverview(memberId),
    enabled: Boolean(memberId),
  })
  const { data: overview, isLoading } = overviewQuery

  const [logOpen, setLogOpen] = useState(false)
  const [logForm, setLogForm] = useState<Omit<MedicalBodyLogPayload, "memberId">>({
    recordDate: todayStr(),
    weightKg: 70,
    bodyFatPct: null,
    waistCm: null,
    remark: "",
  })

  const [goalOpen, setGoalOpen] = useState(false)
  const [goalForm, setGoalForm] = useState<Omit<MedicalBodyGoalPayload, "memberId">>({
    heightCm: null,
    startWeightKg: null,
    targetWeightKg: null,
    targetDate: "",
    remark: "",
  })

  const openGoalModal = () => {
    setGoalForm({
      heightCm: overview?.goal.heightCm ?? null,
      startWeightKg: overview?.goal.startWeightKg ?? overview?.latestWeightKg ?? null,
      targetWeightKg: overview?.goal.targetWeightKg ?? null,
      targetDate: overview?.goal.targetDate ?? "",
      remark: overview?.goal.remark ?? "",
    })
    setGoalOpen(true)
  }

  const openLogModal = () => {
    setLogForm({
      recordDate: todayStr(),
      weightKg: overview?.latestWeightKg ?? overview?.goal.startWeightKg ?? 65,
      bodyFatPct: null,
      waistCm: null,
      remark: "",
    })
    setLogOpen(true)
  }

  const saveGoalMutation = useMutation({
    mutationFn: () =>
      upsertMedicalBodyGoal({
        memberId,
        ...goalForm,
        targetDate: goalForm.targetDate?.trim() ? goalForm.targetDate.trim() : null,
      }),
    onSuccess: async () => {
      toast.success("减重目标已保存")
      setGoalOpen(false)
      await queryClient.invalidateQueries({ queryKey: ["medical", "body", memberId] })
    },
  })

  const saveLogMutation = useMutation({
    mutationFn: () =>
      createMedicalBodyLog({
        memberId,
        ...logForm,
      }),
    onSuccess: async () => {
      toast.success("体重打卡已记录")
      setLogOpen(false)
      await queryClient.invalidateQueries({ queryKey: ["medical", "body", memberId] })
    },
  })

  const deleteLogMutation = useMutation({
    mutationFn: (id: string) => deleteMedicalBodyLog(id),
    onSuccess: async () => {
      toast.success("记录已删除")
      await queryClient.invalidateQueries({ queryKey: ["medical", "body", memberId] })
    },
  })

  const handleDeleteLog = async (id: string, date: string, weight: number) => {
    const ok = await confirm({
      title: `删除 ${date}（${Number(weight).toFixed(1)} kg）的打卡记录？`,
      destructive: true,
    })
    if (ok) deleteLogMutation.mutate(id)
  }

  const logs = overview?.logs ?? []
  const chartData = useMemo(
    () =>
      [...logs]
        .reverse()
        .map((item) => ({
          date: item.recordDate.slice(5),
          weight: Number(item.weightKg),
          bodyFat: item.bodyFatPct != null ? Number(item.bodyFatPct) : undefined,
        })),
    [logs],
  )

  const changeStr =
    overview?.changeFromStart != null
      ? `${overview.changeFromStart > 0 ? "+" : ""}${Number(overview.changeFromStart).toFixed(2)} kg`
      : "未设起始体重"

  const toTargetStr =
    overview?.toTarget != null
      ? overview.toTarget <= 0
        ? "已达成目标 🎉"
        : `还差 ${Number(overview.toTarget).toFixed(2)} kg`
      : "未设目标"

  if (membersQuery.isError && !membersQuery.data) {
    return (
      <div className="space-y-6">
        <PageHeader title="身材管理" description="记录体重、体脂与腰围变化，追踪减重目标进度。" />
        <Card>
          <QueryErrorState
            title="健康档案成员加载失败"
            description="无法读取成员列表，请稍后重试。"
            onRetry={() => void membersQuery.refetch()}
          />
        </Card>
      </div>
    )
  }

  if (!membersLoading && members.length === 0) {
    return (
      <div className="space-y-6">
        <PageHeader title="身材管理" description="记录体重、体脂与腰围变化，追踪减重目标进度。" />
        <Card>
          <EmptyState
            icon={Scale}
            title="请先创建健康档案成员"
            description="身材管理挂在家庭成员档案下，请先到「健康 → 健康档案」创建一个成员。"
          />
        </Card>
      </div>
    )
  }

  return (
    <div className="space-y-6">
      <PageHeader
        title="身材管理"
        description="每日体重、体脂与腰围打卡，自动计算 BMI 并追踪减重进度。"
        actions={
          <div className="flex flex-wrap items-center gap-2">
            {members.length > 0 && (
              <Select value={memberId} onValueChange={setMemberId}>
                <SelectTrigger className="h-8 w-36 text-xs">
                  <SelectValue placeholder="选择成员" />
                </SelectTrigger>
                <SelectContent>
                  {members.map((m) => (
                    <SelectItem key={m.id} value={m.id}>
                      {m.name}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            )}
            {canEdit && (
              <Button size="sm" variant="outline" onClick={openGoalModal} disabled={!memberId}>
                <Target className="mr-1.5 size-4" />
                设置目标
              </Button>
            )}
            {canAdd && (
              <Button size="sm" onClick={openLogModal} disabled={!memberId}>
                <Plus className="mr-1.5 size-4" />
                记一次体重
              </Button>
            )}
          </div>
        }
      />

      {(membersQuery.isError || overviewQuery.isError) && (
        <QueryErrorState
          compact
          title={membersQuery.isError ? "健康档案成员加载失败" : "身材数据加载失败"}
          onRetry={() => {
            if (membersQuery.isError) void membersQuery.refetch()
            if (overviewQuery.isError) void overviewQuery.refetch()
          }}
        />
      )}

      <SummaryStrip
        loading={isLoading}
        items={[
          {
            label: "当前体重",
            value: overview?.latestWeightKg != null ? `${Number(overview.latestWeightKg).toFixed(2)} kg` : "—",
            hint:
              overview?.latestBmi != null
                ? `BMI ${Number(overview.latestBmi).toFixed(1)}（${overview.bmiLabel}）`
                : "设置身高后自动算 BMI",
            icon: Scale,
          },
          {
            label: "较起始变化",
            value: changeStr,
            hint:
              overview?.goal.startWeightKg != null
                ? `起始 ${Number(overview.goal.startWeightKg).toFixed(1)} kg`
                : "可在「设置目标」中录入",
            icon: TrendingDown,
            tone:
              overview?.changeFromStart != null && overview.changeFromStart < 0 ? "success" : "default",
          },
          {
            label: "目标进度",
            value: toTargetStr,
            hint:
              overview?.goal.targetWeightKg != null
                ? `目标 ${Number(overview.goal.targetWeightKg).toFixed(1)} kg${overview.goal.targetDate ? ` · ${overview.goal.targetDate}` : ""}`
                : "暂未设置目标体重",
            icon: Target,
            tone: overview?.toTarget != null && overview.toTarget <= 0 ? "success" : "default",
          },
          {
            label: "最新体脂 / 腰围",
            value:
              overview?.latestBodyFat != null
                ? `${Number(overview.latestBodyFat).toFixed(1)}%`
                : overview?.latestWaistCm != null
                  ? `${Number(overview.latestWaistCm).toFixed(1)} cm`
                  : "—",
            hint:
              overview?.latestWaistCm != null
                ? `腰围 ${Number(overview.latestWaistCm).toFixed(1)} cm · 共 ${overview.logCount} 次打卡`
                : `共 ${overview?.logCount ?? 0} 次打卡`,
            icon: Activity,
          },
        ]}
      />

      <Card>
        <CardHeader className="pb-2">
          <CardTitle className="text-sm font-medium">体重变化趋势</CardTitle>
        </CardHeader>
        <CardContent>
          {overviewQuery.isError && !overviewQuery.data ? (
            <QueryErrorState
              title="身材数据加载失败"
              description="暂时无法读取体重与体脂记录，请稍后重试。"
              onRetry={() => void overviewQuery.refetch()}
            />
          ) : chartData.length === 0 ? (
            <EmptyState
              icon={Ruler}
              title="还没有体重打卡记录"
              description="点击右上角「记一次体重」开始记录第一天，趋势图会自动生成。"
            />
          ) : (
            <div className="h-64 w-full">
              <ResponsiveContainer width="100%" height="100%">
                <AreaChart data={chartData} margin={{ top: 10, right: 16, left: -12, bottom: 0 }}>
                  <defs>
                    <linearGradient id="weightFill" x1="0" y1="0" x2="0" y2="1">
                      <stop offset="5%" stopColor="#2563eb" stopOpacity={0.22} />
                      <stop offset="95%" stopColor="#2563eb" stopOpacity={0.02} />
                    </linearGradient>
                  </defs>
                  <CartesianGrid strokeDasharray="3 3" className="stroke-border/60" />
                  <XAxis dataKey="date" tick={{ fontSize: 11 }} />
                  <YAxis domain={["auto", "auto"]} tick={{ fontSize: 11 }} unit="kg" />
                  <Tooltip formatter={(val) => [`${Number(val).toFixed(2)} kg`, "体重"]} />
                  {overview?.goal.targetWeightKg != null && (
                    <ReferenceLine
                      y={Number(overview.goal.targetWeightKg)}
                      stroke="#16a34a"
                      strokeDasharray="4 4"
                      label={{ value: `目标 ${Number(overview.goal.targetWeightKg).toFixed(1)}kg`, position: "insideTopRight", fontSize: 11, fill: "#16a34a" }}
                    />
                  )}
                  <Area
                    type="monotone"
                    dataKey="weight"
                    stroke="#2563eb"
                    strokeWidth={2}
                    fill="url(#weightFill)"
                  />
                </AreaChart>
              </ResponsiveContainer>
            </div>
          )}
        </CardContent>
      </Card>

      {logs.length > 0 && (
        <Card className="p-4">
          <div className="mb-3 text-sm font-medium">打卡明细</div>
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>日期</TableHead>
                <TableHead className="text-right">体重 (kg)</TableHead>
                <TableHead className="text-right">BMI</TableHead>
                <TableHead className="text-right">体脂率</TableHead>
                <TableHead className="text-right">腰围</TableHead>
                <TableHead>备注</TableHead>
                <TableHead className="text-right">操作</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {logs.map((item) => (
                <TableRow key={item.id}>
                  <TableCell className="font-medium">{item.recordDate}</TableCell>
                  <TableCell className="text-right font-semibold">
                    {Number(item.weightKg).toFixed(2)}
                  </TableCell>
                  <TableCell className="text-right">
                    {item.bmi != null ? <Badge variant="outline">{Number(item.bmi).toFixed(1)}</Badge> : "—"}
                  </TableCell>
                  <TableCell className="text-right">
                    {item.bodyFatPct != null ? `${Number(item.bodyFatPct).toFixed(1)}%` : "—"}
                  </TableCell>
                  <TableCell className="text-right">
                    {item.waistCm != null ? `${Number(item.waistCm).toFixed(1)} cm` : "—"}
                  </TableCell>
                  <TableCell className="max-w-[240px] truncate text-xs text-muted-foreground">
                    {item.remark || "—"}
                  </TableCell>
                  <TableCell className="text-right">
                    {canDelete && (
                      <Button
                        variant="ghost"
                        size="icon"
                        className="size-7 text-destructive"
                        onClick={() => void handleDeleteLog(item.id, item.recordDate, item.weightKg)}
                      >
                        <Trash2 className="size-3.5" />
                      </Button>
                    )}
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </Card>
      )}

      {/* 体重打卡弹窗 */}
      <Dialog open={logOpen} onOpenChange={setLogOpen}>
        <DialogContent className="sm:max-w-md">
          <DialogHeader>
            <DialogTitle>记一次体重</DialogTitle>
          </DialogHeader>
          <div className="grid gap-3 py-2">
            <div className="grid grid-cols-2 gap-3">
              <div className="space-y-1.5">
                <Label>日期 *</Label>
                <DatePicker
                  value={logForm.recordDate}
                  onChange={(v) => setLogForm({ ...logForm, recordDate: v })}
                  clearable={false}
                />
              </div>
              <div className="space-y-1.5">
                <Label>体重 (kg) *</Label>
                <Input
                  type="number"
                  min={1}
                  max={500}
                  step="0.05"
                  value={logForm.weightKg}
                  onChange={(e) => setLogForm({ ...logForm, weightKg: Number(e.target.value) || 0 })}
                />
              </div>
            </div>
            <div className="grid grid-cols-2 gap-3">
              <div className="space-y-1.5">
                <Label>体脂率 (%)</Label>
                <Input
                  type="number"
                  min={1}
                  max={80}
                  step="0.1"
                  placeholder="可选"
                  value={logForm.bodyFatPct ?? ""}
                  onChange={(e) =>
                    setLogForm({
                      ...logForm,
                      bodyFatPct: e.target.value ? Number(e.target.value) : null,
                    })
                  }
                />
              </div>
              <div className="space-y-1.5">
                <Label>腰围 (cm)</Label>
                <Input
                  type="number"
                  min={20}
                  max={250}
                  step="0.5"
                  placeholder="可选"
                  value={logForm.waistCm ?? ""}
                  onChange={(e) =>
                    setLogForm({
                      ...logForm,
                      waistCm: e.target.value ? Number(e.target.value) : null,
                    })
                  }
                />
              </div>
            </div>
            <div className="space-y-1.5">
              <Label>备注</Label>
              <Textarea
                rows={2}
                placeholder="例如：晨起空腹、晚上跑步 5km"
                value={logForm.remark ?? ""}
                onChange={(e) => setLogForm({ ...logForm, remark: e.target.value })}
              />
            </div>
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setLogOpen(false)}>
              取消
            </Button>
            <Button
              disabled={saveLogMutation.isPending || logForm.weightKg <= 0}
              onClick={() => saveLogMutation.mutate()}
            >
              保存打卡
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      {/* 减重目标弹窗 */}
      <Dialog open={goalOpen} onOpenChange={setGoalOpen}>
        <DialogContent className="sm:max-w-md">
          <DialogHeader>
            <DialogTitle>设置身高与减重目标</DialogTitle>
          </DialogHeader>
          <div className="grid gap-3 py-2">
            <div className="grid grid-cols-2 gap-3">
              <div className="space-y-1.5">
                <Label>身高 (cm)</Label>
                <Input
                  type="number"
                  min={50}
                  max={260}
                  step="0.5"
                  placeholder="用于自动算 BMI"
                  value={goalForm.heightCm ?? ""}
                  onChange={(e) =>
                    setGoalForm({
                      ...goalForm,
                      heightCm: e.target.value ? Number(e.target.value) : null,
                    })
                  }
                />
              </div>
              <div className="space-y-1.5">
                <Label>起始体重 (kg)</Label>
                <Input
                  type="number"
                  min={1}
                  max={500}
                  step="0.1"
                  value={goalForm.startWeightKg ?? ""}
                  onChange={(e) =>
                    setGoalForm({
                      ...goalForm,
                      startWeightKg: e.target.value ? Number(e.target.value) : null,
                    })
                  }
                />
              </div>
            </div>
            <div className="grid grid-cols-2 gap-3">
              <div className="space-y-1.5">
                <Label>目标体重 (kg)</Label>
                <Input
                  type="number"
                  min={1}
                  max={500}
                  step="0.1"
                  value={goalForm.targetWeightKg ?? ""}
                  onChange={(e) =>
                    setGoalForm({
                      ...goalForm,
                      targetWeightKg: e.target.value ? Number(e.target.value) : null,
                    })
                  }
                />
              </div>
              <div className="space-y-1.5">
                <Label>目标日期</Label>
                <DatePicker
                  value={goalForm.targetDate ?? ""}
                  onChange={(v) => setGoalForm({ ...goalForm, targetDate: v })}
                  placeholder="可选目标日期"
                />
              </div>
            </div>
            <div className="space-y-1.5">
              <Label>备注/计划</Label>
              <Textarea
                rows={2}
                placeholder="例如：控制晚饭碳水，每周有氧 3 次"
                value={goalForm.remark ?? ""}
                onChange={(e) => setGoalForm({ ...goalForm, remark: e.target.value })}
              />
            </div>
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setGoalOpen(false)}>
              取消
            </Button>
            <Button disabled={saveGoalMutation.isPending} onClick={() => saveGoalMutation.mutate()}>
              保存目标
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  )
}

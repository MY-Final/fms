import { useEffect, useState } from "react"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { CalendarClock, CircleDollarSign, Lock, Pencil, Plus, ReceiptText, ShieldCheck, Stethoscope, Trash2, Upload } from "lucide-react"
import { useSearchParams } from "react-router-dom"
import { toast } from "sonner"

import {
  createMedicalExpense,
  createMedicalVisit,
  deleteMedicalExpense,
  deleteMedicalVisit,
  getMedicalVisitStats,
  listMedicalExpenses,
  listMedicalMembers,
  pageMedicalVisits,
  updateMedicalVisit,
  type MedicalExpensePayload,
  type MedicalFeeType,
  type MedicalReimburseStatus,
  type MedicalVisibility,
  type MedicalVisitPayload,
  type MedicalVisitType,
  type MedicalVisitVO,
} from "@/api/medical"
import { useConfirm } from "@/components/shared/confirm-dialog"
import { DatePicker } from "@/components/shared/date-picker"
import { DateRangePicker, type DateRangeValue } from "@/components/shared/date-range-picker"
import { dateRangeFromUrl } from "@/lib/date-range"
import { EmptyState } from "@/components/shared/empty-state"
import { QueryErrorState } from "@/components/shared/query-error-state"
import { ImportDialog } from "@/components/shared/import-dialog"
import { PageHeader } from "@/components/shared/page-header"
import { SearchInput } from "@/components/shared/search-input"
import { SummaryStrip } from "@/components/shared/summary-strip"
import { TablePagination } from "@/components/shared/table-pagination"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card } from "@/components/ui/card"
import { Dialog, DialogContent, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table"
import { Textarea } from "@/components/ui/textarea"
import { useAuth } from "@/lib/auth"
import {
  medicalFeeTypeLabels,
  medicalReimburseLabels,
  medicalVisitTypeLabels,
} from "@/lib/constants"

const todayStr = () => new Date().toISOString().slice(0, 10)

const emptyVisitForm = (memberId = ""): MedicalVisitPayload => ({
  memberId,
  visitType: "OUTPATIENT",
  visitDate: todayStr(),
  hospital: "",
  department: "",
  doctor: "",
  diagnosis: "",
  treatmentSummary: "",
  followUpDate: "",
  remindDays: 3,
  totalAmount: 0,
  insuranceAmount: 0,
  selfPayAmount: 0,
  commercialAmount: 0,
  reimburseStatus: "NONE",
  visibility: "FAMILY",
  remark: "",
})

export function MedicalVisitsPage() {
  const { hasPermission } = useAuth()
  const confirm = useConfirm()
  const queryClient = useQueryClient()

  const [importOpen, setImportOpen] = useState(false)
  const canAdd = hasPermission("medical:visit:add")
  const canEdit = hasPermission("medical:visit:edit")
  const canDelete = hasPermission("medical:visit:delete")
  const canAddExpense = hasPermission("medical:expense:add")
  const canDeleteExpense = hasPermission("medical:expense:delete")

  const [searchParams] = useSearchParams()
  const [current, setCurrent] = useState(1)
  const [keyword, setKeyword] = useState(() => searchParams.get("q") ?? "")
  useEffect(() => {
    const q = searchParams.get("q")
    if (q !== null) {
      setKeyword(q)
      setCurrent(1)
    }
  }, [searchParams])
  const [memberId, setMemberId] = useState<string>("ALL")
  const [reimburseStatus, setReimburseStatus] = useState<string>("ALL")
  const [dateRange, setDateRange] = useState<DateRangeValue>(dateRangeFromUrl)

  const [formOpen, setFormOpen] = useState(false)
  const [editing, setEditing] = useState<MedicalVisitVO | null>(null)
  const [form, setForm] = useState<MedicalVisitPayload>(() => emptyVisitForm())

  const [detailVisit, setDetailVisit] = useState<MedicalVisitVO | null>(null)
  const [expForm, setExpForm] = useState<Omit<MedicalExpensePayload, "memberId" | "visitId">>({
    feeType: "MEDICINE",
    itemName: "",
    amount: 0,
    payChannel: "医保卡",
    paidDate: todayStr(),
    reimbursable: true,
  })

  const { data: members = [], isError: membersError, refetch: refetchMembers } = useQuery({
    queryKey: ["medical", "members"],
    queryFn: listMedicalMembers,
  })

  const { data: stats, isLoading: statsLoading, isError: statsError, refetch: refetchStats } = useQuery({
    queryKey: ["medical", "visits", "stats"],
    queryFn: getMedicalVisitStats,
  })

  const { data: pageData, isLoading, isError, refetch } = useQuery({
    queryKey: ["medical", "visits", { current, keyword, memberId, reimburseStatus, from: dateRange.from, to: dateRange.to }],
    queryFn: () =>
      pageMedicalVisits({
        current,
        size: 15,
        keyword: keyword || undefined,
        memberId: memberId === "ALL" ? undefined : memberId,
        reimburseStatus: reimburseStatus === "ALL" ? undefined : reimburseStatus,
        fromDate: dateRange.from || undefined,
        toDate: dateRange.to || undefined,
      }),
  })

  const { data: expenses = [], isError: expensesError, refetch: refetchExpenses } = useQuery({
    queryKey: ["medical", "expenses", detailVisit?.id],
    queryFn: () => listMedicalExpenses({ visitId: detailVisit!.id }),
    enabled: Boolean(detailVisit),
  })

  const invalidateAll = async () => {
    await Promise.all([
      queryClient.invalidateQueries({ queryKey: ["medical", "visits"] }),
      queryClient.invalidateQueries({ queryKey: ["medical", "members"] }),
    ])
  }

  const saveMutation = useMutation({
    mutationFn: () => {
      const payload: MedicalVisitPayload = {
        ...form,
        followUpDate: form.followUpDate?.trim() ? form.followUpDate.trim() : null,
      }
      return editing ? updateMedicalVisit(editing.id, payload) : createMedicalVisit(payload)
    },
    onSuccess: async () => {
      toast.success(editing ? "就诊记录已更新" : "就诊记录已保存")
      setFormOpen(false)
      await invalidateAll()
    },
  })

  const deleteMutation = useMutation({
    mutationFn: (id: string) => deleteMedicalVisit(id),
    onSuccess: async (_, id) => {
      toast.success("就诊记录已删除")
      if (detailVisit?.id === id) setDetailVisit(null)
      await Promise.all([
        invalidateAll(),
        queryClient.invalidateQueries({ queryKey: ["medical", "expenses"] }),
      ])
    },
  })

  const addExpenseMutation = useMutation({
    mutationFn: () =>
      createMedicalExpense({
        ...expForm,
        memberId: detailVisit!.memberId,
        visitId: detailVisit!.id,
      }),
    onSuccess: async () => {
      toast.success("消费明细已添加")
      setExpForm({ ...expForm, itemName: "", amount: 0 })
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: ["medical", "expenses", detailVisit?.id] }),
        queryClient.invalidateQueries({ queryKey: ["medical", "visits"] }),
      ])
    },
  })

  const delExpenseMutation = useMutation({
    mutationFn: (id: string) => deleteMedicalExpense(id),
    onSuccess: async () => {
      toast.success("消费明细已删除")
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: ["medical", "expenses", detailVisit?.id] }),
        queryClient.invalidateQueries({ queryKey: ["medical", "visits"] }),
      ])
    },
  })

  const openCreate = () => {
    if (members.length === 0) {
      toast.warning("请先在「健康档案」中创建一个就诊人")
      return
    }
    setEditing(null)
    setForm(emptyVisitForm(members[0].id))
    setFormOpen(true)
  }

  const openEdit = (v: MedicalVisitVO) => {
    setEditing(v)
    setForm({
      memberId: v.memberId,
      visitType: v.visitType,
      visitDate: v.visitDate,
      hospital: v.hospital,
      department: v.department ?? "",
      doctor: v.doctor ?? "",
      diagnosis: v.diagnosis ?? "",
      treatmentSummary: v.treatmentSummary ?? "",
      followUpDate: v.followUpDate ?? "",
      remindDays: v.remindDays,
      totalAmount: Number(v.totalAmount),
      insuranceAmount: Number(v.insuranceAmount),
      selfPayAmount: Number(v.selfPayAmount),
      commercialAmount: Number(v.commercialAmount),
      reimburseStatus: v.reimburseStatus,
      visibility: v.visibility,
      remark: v.remark ?? "",
    })
    setFormOpen(true)
  }

  const handleDelete = async (v: MedicalVisitVO) => {
    const ok = await confirm({
      title: `删除 ${v.visitDate}「${v.hospital}」的就诊记录？`,
      description: "关联的消费明细也会一并删除。",
      destructive: true,
    })
    if (ok) deleteMutation.mutate(v.id)
  }

  const handleDeleteExpense = async (itemName: string, id: string) => {
    const ok = await confirm({
      title: `删除消费明细「${itemName}」？`,
      description: "记录会移入回收站，可在回收站恢复。",
      destructive: true,
    })
    if (ok) delExpenseMutation.mutate(id)
  }

  const records = pageData?.records ?? []

  return (
    <div className="space-y-6">
      <PageHeader
        title="就诊与医疗消费"
        description="记录医院就诊诊断、医保与自付费用、商保报销进度及复诊日期。"
        actions={
          canAdd && (
            <>
              <Button variant="outline" size="sm" onClick={() => setImportOpen(true)}>
                <Upload /> 批量导入
              </Button>
              <Button size="sm" onClick={openCreate}>
                <Plus className="mr-1.5 size-4" />
                记一次就诊
              </Button>
            </>
          )
        }
      />

      <ImportDialog
        open={importOpen}
        onOpenChange={setImportOpen}
        title="批量导入就诊记录"
        description="支持 .xlsx 或 .csv 文件（最大 10MB，最多 5000 行）。就诊人按姓名匹配健康档案成员，需先建档案。"
        templateUrl="/medical/visits/import/template"
        importUrl="/medical/visits/import"
        templatePrefix="medical-visit-import-template"
        successLabel="就诊记录"
        onImported={() => void queryClient.invalidateQueries()}
      />

      <SummaryStrip
        loading={statsLoading}
        items={[
          {
            label: "累计医疗总费用",
            value: `¥${Number(stats?.totalAmount ?? 0).toFixed(2)}`,
            hint: `共 ${stats?.visitCount ?? 0} 次就诊`,
            icon: Stethoscope,
          },
          {
            label: "医保支付",
            value: `¥${Number(stats?.insuranceAmount ?? 0).toFixed(2)}`,
            hint: `商保报销 ¥${Number(stats?.commercialAmount ?? 0).toFixed(2)}`,
            icon: ShieldCheck,
            tone: "success",
          },
          {
            label: "个人自付现金",
            value: `¥${Number(stats?.selfPayAmount ?? 0).toFixed(2)}`,
            hint: `待理赔 ${stats?.pendingReimburseCount ?? 0} 笔`,
            icon: CircleDollarSign,
          },
          {
            label: "近期复诊提醒",
            value: `${stats?.upcomingFollowUpCount ?? 0} 次`,
            hint: "未来 14 天内",
            icon: CalendarClock,
            tone: (stats?.upcomingFollowUpCount ?? 0) > 0 ? "warning" : "default",
          },
        ]}
      />

      {(isError || statsError || membersError) && (
        <QueryErrorState
          compact
          title={isError ? "就诊记录加载失败" : "部分医疗数据加载失败"}
          onRetry={() => {
            if (isError) void refetch()
            if (statsError) void refetchStats()
            if (membersError) void refetchMembers()
          }}
        />
      )}

      <Card className="p-4">
        <div className="mb-4 flex flex-wrap items-center gap-3">
          <SearchInput
            value={keyword}
            onChange={(v) => {
              setKeyword(v)
              setCurrent(1)
            }}
            placeholder="搜索医院、科室、医生或诊断"
            className="w-64"
          />
          <Select
            value={memberId}
            onValueChange={(v) => {
              setMemberId(v)
              setCurrent(1)
            }}
          >
            <SelectTrigger className="w-36">
              <SelectValue placeholder="就诊人" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="ALL">全部成员</SelectItem>
              {members.map((m) => (
                <SelectItem key={m.id} value={m.id}>
                  {m.name}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
          <Select
            value={reimburseStatus}
            onValueChange={(v) => {
              setReimburseStatus(v)
              setCurrent(1)
            }}
          >
            <SelectTrigger className="w-36">
              <SelectValue placeholder="报销状态" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="ALL">全部报销状态</SelectItem>
              {Object.entries(medicalReimburseLabels).map(([k, label]) => (
                <SelectItem key={k} value={k}>
                  {label}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
          <DateRangePicker
            value={dateRange}
            onChange={(next) => {
              setDateRange(next)
              setCurrent(1)
            }}
          />
        </div>

        {isLoading ? (
          <div className="py-10 text-center text-sm text-muted-foreground">加载中...</div>
        ) : isError ? (
          <QueryErrorState
            title="就诊记录加载失败"
            description="暂时无法读取就诊记录，请稍后重试。"
            onRetry={() => void refetch()}
          />
        ) : records.length === 0 ? (
          <EmptyState
            icon={Stethoscope}
            title="暂无就诊记录"
            description="点击右上角「记一次就诊」录入就诊诊断与消费明细。"
          />
        ) : (
          <>
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>就诊日期</TableHead>
                  <TableHead>就诊人</TableHead>
                  <TableHead>医院 / 科室</TableHead>
                  <TableHead>类型</TableHead>
                  <TableHead>诊断摘要</TableHead>
                  <TableHead className="text-right">总费用</TableHead>
                  <TableHead className="text-right">自付 / 医保</TableHead>
                  <TableHead>报销状态</TableHead>
                  <TableHead className="text-right">操作</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {records.map((v) => (
                  <TableRow
                    key={v.id}
                    className="cursor-pointer"
                    onClick={() => setDetailVisit(v)}
                  >
                    <TableCell className="whitespace-nowrap">
                      <div className="font-medium">{v.visitDate}</div>
                      {v.followUpDate && (
                        <div className="text-[11px] text-amber-600">复诊: {v.followUpDate}</div>
                      )}
                    </TableCell>
                    <TableCell>
                      <div className="flex items-center gap-1">
                        <span>{v.memberName}</span>
                        {v.visibility === "PRIVATE" && (
                          <Lock className="size-3 text-muted-foreground" aria-label="仅自己可见" />
                        )}
                      </div>
                    </TableCell>
                    <TableCell>
                      <div className="font-medium">{v.hospital}</div>
                      {v.department && (
                        <div className="text-xs text-muted-foreground">
                          {v.department}
                          {v.doctor ? ` · ${v.doctor}` : ""}
                        </div>
                      )}
                    </TableCell>
                    <TableCell>
                      <Badge variant="outline">{medicalVisitTypeLabels[v.visitType] ?? v.visitType}</Badge>
                    </TableCell>
                    <TableCell className="max-w-[200px] truncate text-xs">
                      {v.diagnosis || "—"}
                    </TableCell>
                    <TableCell className="text-right font-medium">
                      ¥{Number(v.totalAmount).toFixed(2)}
                    </TableCell>
                    <TableCell className="text-right text-xs">
                      <div>自付 ¥{Number(v.selfPayAmount).toFixed(2)}</div>
                      <div className="text-muted-foreground">医保 ¥{Number(v.insuranceAmount).toFixed(2)}</div>
                    </TableCell>
                    <TableCell>
                      <Badge variant={v.reimburseStatus === "PENDING" ? "secondary" : "outline"}>
                        {medicalReimburseLabels[v.reimburseStatus] ?? v.reimburseStatus}
                      </Badge>
                    </TableCell>
                    <TableCell className="text-right" onClick={(e) => e.stopPropagation()}>
                      <div className="flex justify-end gap-1">
                        <Button
                          variant="ghost"
                          size="icon"
                          className="size-7"
                          title="查看详情与明细"
                          onClick={() => setDetailVisit(v)}
                        >
                          <ReceiptText className="size-3.5" />
                        </Button>
                        {canEdit && (
                          <Button variant="ghost" size="icon" className="size-7" onClick={() => openEdit(v)}>
                            <Pencil className="size-3.5" />
                          </Button>
                        )}
                        {canDelete && (
                          <Button
                            variant="ghost"
                            size="icon"
                            className="size-7 text-destructive"
                            onClick={() => void handleDelete(v)}
                          >
                            <Trash2 className="size-3.5" />
                          </Button>
                        )}
                      </div>
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>

            <TablePagination
              current={pageData?.current ?? 1}
              size={pageData?.size ?? 15}
              total={pageData?.total ?? 0}
              pages={pageData?.pages ?? 0}
              onPageChange={setCurrent}
            />
          </>
        )}
      </Card>

      {/* 新增/编辑就诊记录 */}
      <Dialog open={formOpen} onOpenChange={setFormOpen}>
        <DialogContent className="max-h-[calc(100dvh-2rem)] overflow-y-auto sm:max-w-xl">
          <DialogHeader>
            <DialogTitle>{editing ? "编辑就诊记录" : "记一次就诊"}</DialogTitle>
          </DialogHeader>
          <div className="grid gap-3 py-2">
            <div className="grid grid-cols-3 gap-3">
              <div className="space-y-1.5">
                <Label>就诊人 *</Label>
                <Select value={form.memberId} onValueChange={(v) => setForm({ ...form, memberId: v })}>
                  <SelectTrigger className="w-full">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    {members.map((m) => (
                      <SelectItem key={m.id} value={m.id}>
                        {m.name}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>
              <div className="space-y-1.5">
                <Label>就诊类型</Label>
                <Select
                  value={form.visitType}
                  onValueChange={(v) => setForm({ ...form, visitType: v as MedicalVisitType })}
                >
                  <SelectTrigger className="w-full">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    {Object.entries(medicalVisitTypeLabels).map(([k, label]) => (
                      <SelectItem key={k} value={k}>
                        {label}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>
              <div className="space-y-1.5">
                <Label>就诊日期 *</Label>
                <DatePicker
                  value={form.visitDate}
                  onChange={(v) => setForm({ ...form, visitDate: v })}
                  clearable={false}
                />
              </div>
            </div>

            <div className="grid grid-cols-3 gap-3">
              <div className="space-y-1.5">
                <Label>医院名称 *</Label>
                <Input
                  value={form.hospital}
                  onChange={(e) => setForm({ ...form, hospital: e.target.value })}
                  placeholder="如：华西医院"
                />
              </div>
              <div className="space-y-1.5">
                <Label>科室</Label>
                <Input
                  value={form.department ?? ""}
                  onChange={(e) => setForm({ ...form, department: e.target.value })}
                  placeholder="如：呼吸内科"
                />
              </div>
              <div className="space-y-1.5">
                <Label>接诊医生</Label>
                <Input
                  value={form.doctor ?? ""}
                  onChange={(e) => setForm({ ...form, doctor: e.target.value })}
                />
              </div>
            </div>

            <div className="space-y-1.5">
              <Label>诊断 / 主诉</Label>
              <Input
                value={form.diagnosis ?? ""}
                onChange={(e) => setForm({ ...form, diagnosis: e.target.value })}
              />
            </div>

            <div className="space-y-1.5">
              <Label>医嘱与用药摘要</Label>
              <Textarea
                rows={2}
                value={form.treatmentSummary ?? ""}
                onChange={(e) => setForm({ ...form, treatmentSummary: e.target.value })}
              />
            </div>

            <div className="grid grid-cols-4 gap-3">
              <div className="space-y-1.5">
                <Label>总费用</Label>
                <Input
                  type="number"
                  min={0}
                  step="0.01"
                  value={form.totalAmount}
                  onChange={(e) => setForm({ ...form, totalAmount: Number(e.target.value) || 0 })}
                />
              </div>
              <div className="space-y-1.5">
                <Label>医保支付</Label>
                <Input
                  type="number"
                  min={0}
                  step="0.01"
                  value={form.insuranceAmount}
                  onChange={(e) => setForm({ ...form, insuranceAmount: Number(e.target.value) || 0 })}
                />
              </div>
              <div className="space-y-1.5">
                <Label>个人自付</Label>
                <Input
                  type="number"
                  min={0}
                  step="0.01"
                  value={form.selfPayAmount}
                  onChange={(e) => setForm({ ...form, selfPayAmount: Number(e.target.value) || 0 })}
                />
              </div>
              <div className="space-y-1.5">
                <Label>商保报销</Label>
                <Input
                  type="number"
                  min={0}
                  step="0.01"
                  value={form.commercialAmount}
                  onChange={(e) => setForm({ ...form, commercialAmount: Number(e.target.value) || 0 })}
                />
              </div>
            </div>

            <div className="grid grid-cols-3 gap-3">
              <div className="space-y-1.5">
                <Label>报销状态</Label>
                <Select
                  value={form.reimburseStatus}
                  onValueChange={(v) => setForm({ ...form, reimburseStatus: v as MedicalReimburseStatus })}
                >
                  <SelectTrigger className="w-full">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    {Object.entries(medicalReimburseLabels).map(([k, label]) => (
                      <SelectItem key={k} value={k}>
                        {label}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>
              <div className="space-y-1.5">
                <Label>复诊日期</Label>
                <DatePicker
                  value={form.followUpDate ?? ""}
                  onChange={(v) => setForm({ ...form, followUpDate: v })}
                  placeholder="可选复诊日期"
                />
              </div>
              <div className="space-y-1.5">
                <Label>可见性（隐私）</Label>
                <Select
                  value={form.visibility}
                  onValueChange={(v) => setForm({ ...form, visibility: v as MedicalVisibility })}
                >
                  <SelectTrigger className="w-full">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="FAMILY">空间成员可见</SelectItem>
                    <SelectItem value="PRIVATE">仅本人与所有者可见</SelectItem>
                  </SelectContent>
                </Select>
              </div>
            </div>
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setFormOpen(false)}>
              取消
            </Button>
            <Button
              disabled={saveMutation.isPending || !form.memberId || !form.hospital.trim()}
              onClick={() => saveMutation.mutate()}
            >
              保存
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      {/* 就诊详情与消费明细一体化弹窗 */}
      <Dialog open={Boolean(detailVisit)} onOpenChange={(o) => !o && setDetailVisit(null)}>
        <DialogContent className="max-h-[calc(100dvh-2rem)] overflow-y-auto sm:max-w-2xl">
          <DialogHeader>
            <div className="flex flex-wrap items-center justify-between gap-2 pr-6">
              <div className="space-y-1">
                <div className="flex flex-wrap items-center gap-2">
                  <DialogTitle>{detailVisit?.hospital}</DialogTitle>
                  {detailVisit && (
                    <>
                      <Badge variant="outline">
                        {medicalVisitTypeLabels[detailVisit.visitType] ?? detailVisit.visitType}
                      </Badge>
                      <Badge variant={detailVisit.reimburseStatus === "PENDING" ? "secondary" : "outline"}>
                        {medicalReimburseLabels[detailVisit.reimburseStatus] ?? detailVisit.reimburseStatus}
                      </Badge>
                      {detailVisit.visibility === "PRIVATE" && (
                        <Badge variant="secondary" className="gap-1">
                          <Lock className="size-3" />
                          仅自己可见
                        </Badge>
                      )}
                    </>
                  )}
                </div>
                <div className="text-xs text-muted-foreground">
                  {detailVisit?.visitDate} · 就诊人：{detailVisit?.memberName}
                  {detailVisit?.department ? ` · ${detailVisit.department}` : ""}
                  {detailVisit?.doctor ? ` · ${detailVisit.doctor}` : ""}
                </div>
              </div>
              {canEdit && detailVisit && (
                <Button
                  size="sm"
                  variant="outline"
                  onClick={() => {
                    const target = detailVisit
                    setDetailVisit(null)
                    openEdit(target)
                  }}
                >
                  <Pencil className="mr-1.5 size-3.5" />
                  编辑就诊
                </Button>
              )}
            </div>
          </DialogHeader>

          {detailVisit && (
            <div className="space-y-4">
              {/* 主表信息 */}
              <div className="space-y-2.5 rounded-lg border border-border bg-muted/20 p-3.5 text-xs">
                <div className="grid grid-cols-2 gap-3 sm:grid-cols-4">
                  <div>
                    <div className="text-muted-foreground">总费用</div>
                    <div className="mt-0.5 text-sm font-semibold">
                      ¥{Number(detailVisit.totalAmount).toFixed(2)}
                    </div>
                  </div>
                  <div>
                    <div className="text-muted-foreground">医保支付</div>
                    <div className="mt-0.5 text-sm font-semibold text-emerald-600">
                      ¥{Number(detailVisit.insuranceAmount).toFixed(2)}
                    </div>
                  </div>
                  <div>
                    <div className="text-muted-foreground">个人自付</div>
                    <div className="mt-0.5 text-sm font-semibold">
                      ¥{Number(detailVisit.selfPayAmount).toFixed(2)}
                    </div>
                  </div>
                  <div>
                    <div className="text-muted-foreground">商保报销</div>
                    <div className="mt-0.5 text-sm font-semibold">
                      ¥{Number(detailVisit.commercialAmount).toFixed(2)}
                    </div>
                  </div>
                </div>

                <div className="space-y-1.5 border-t border-border/60 pt-2.5">
                  <div>
                    <span className="text-muted-foreground">诊断 / 主诉：</span>
                    <span className="font-medium">{detailVisit.diagnosis || "无"}</span>
                  </div>
                  <div>
                    <span className="text-muted-foreground">医嘱与用药：</span>
                    <span>{detailVisit.treatmentSummary || "无"}</span>
                  </div>
                  {detailVisit.followUpDate && (
                    <div>
                      <span className="text-muted-foreground">复诊日期：</span>
                      <span className="font-medium text-amber-600">{detailVisit.followUpDate}</span>
                    </div>
                  )}
                  {detailVisit.remark && (
                    <div>
                      <span className="text-muted-foreground">备注：</span>
                      <span>{detailVisit.remark}</span>
                    </div>
                  )}
                </div>
              </div>

              {/* 子表：医疗消费明细 */}
              <div className="space-y-2.5">
                <div className="text-xs font-medium text-muted-foreground">医疗消费明细</div>
            {canAddExpense && (
              <div className="grid grid-cols-12 items-end gap-2 rounded-lg border border-border p-3">
                <div className="col-span-3 space-y-1">
                  <Label className="text-xs">分类</Label>
                  <Select
                    value={expForm.feeType}
                    onValueChange={(v) => setExpForm({ ...expForm, feeType: v as MedicalFeeType })}
                  >
                    <SelectTrigger className="h-8 w-full text-xs">
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      {Object.entries(medicalFeeTypeLabels).map(([k, label]) => (
                        <SelectItem key={k} value={k}>
                          {label}
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                </div>
                <div className="col-span-3 space-y-1">
                  <Label className="text-xs">项目名称</Label>
                  <Input
                    className="h-8 text-xs"
                    value={expForm.itemName}
                    onChange={(e) => setExpForm({ ...expForm, itemName: e.target.value })}
                    placeholder="如：血常规"
                  />
                </div>
                <div className="col-span-2 space-y-1">
                  <Label className="text-xs">金额</Label>
                  <Input
                    className="h-8 text-xs"
                    type="number"
                    min={0}
                    step="0.01"
                    value={expForm.amount}
                    onChange={(e) => setExpForm({ ...expForm, amount: Number(e.target.value) || 0 })}
                  />
                </div>
                <div className="col-span-2 space-y-1">
                  <Label className="text-xs">支付方式</Label>
                  <Select
                    value={expForm.payChannel || "医保支付"}
                    onValueChange={(v) => setExpForm({ ...expForm, payChannel: v })}
                  >
                    <SelectTrigger className="h-8 w-full text-xs">
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      {["医保支付", "微信", "支付宝", "银行卡", "现金", "个人自付", "其他"].map((ch) => (
                        <SelectItem key={ch} value={ch}>
                          {ch}
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                </div>
                <div className="col-span-2">
                  <Button
                    size="sm"
                    className="h-8 w-full text-xs"
                    disabled={addExpenseMutation.isPending || !expForm.itemName.trim()}
                    onClick={() => addExpenseMutation.mutate()}
                  >
                    添加
                  </Button>
                </div>
              </div>
            )}

            {expensesError ? (
              <QueryErrorState
                compact
                title="消费明细加载失败"
                onRetry={() => void refetchExpenses()}
              />
            ) : expenses.length === 0 ? (
              <div className="py-6 text-center text-xs text-muted-foreground">暂无消费明细</div>
            ) : (
              <div className="divide-y divide-border rounded-lg border border-border">
                {expenses.map((item) => (
                  <div key={item.id} className="flex items-center justify-between px-3 py-2 text-xs">
                    <div className="flex flex-wrap items-center gap-1.5">
                      <span className="font-medium">{item.itemName}</span>
                      <Badge variant="outline" className="text-[10px]">
                        {medicalFeeTypeLabels[item.feeType] ?? item.feeType}
                      </Badge>
                      {item.payChannel && (
                        <Badge variant="secondary" className="text-[10px]">
                          {item.payChannel}
                        </Badge>
                      )}
                    </div>
                    <div className="flex items-center gap-2">
                      <span className="font-medium">¥{Number(item.amount).toFixed(2)}</span>
                      {canDeleteExpense && (
                        <Button
                          variant="ghost"
                          size="icon"
                          className="size-6 text-destructive"
                          aria-label={`删除消费明细 ${item.itemName}`}
                          onClick={() => void handleDeleteExpense(item.itemName, item.id)}
                        >
                          <Trash2 className="size-3" />
                        </Button>
                      )}
                    </div>
                  </div>
                ))}
              </div>
            )}
              </div>
            </div>
          )}
        </DialogContent>
      </Dialog>
    </div>
  )
}

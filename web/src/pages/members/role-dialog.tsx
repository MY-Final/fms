import { useEffect, useMemo, useState } from "react"
import { Search, ShieldCheck, X } from "lucide-react"
import { toast } from "sonner"

import { createRole, updateRole } from "@/api/system"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Checkbox } from "@/components/ui/checkbox"
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import { Input } from "@/components/ui/input"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { cn } from "@/lib/utils"
import type { PermissionVO, RoleVO } from "@/types/system"

const moduleLabels: Record<string, string> = {
  asset: "资产",
  bill: "账单",
  calendar: "日程",
  note: "笔记",
  relay: "中转",
  shopping: "购物",
  subscription: "订阅",
  system: "系统",
}

const subResourceLabels: Record<string, string> = {
  "asset:item": "资产本身",
  "asset:log": "流水",
  "asset:stock": "库存流水",
  "asset:category": "分类",
  "asset:location": "位置",
  "asset:attachment": "附件",
  "subscription:item": "订阅本身",
  "subscription:payment": "费用记录",
  "bill:item": "账单本身",
  "bill:payment": "缴费记录",
  "note:item": "笔记",
  "calendar:item": "日程与任务",
  "shopping:item": "购物清单",
  "relay:recharge": "中转充值",
  "relay:revenue": "站点收入",
  "relay:checkin": "签到奖励",
  "relay:cost": "运营成本",
  "system:member": "成员管理",
  "system:role": "角色权限",
  "system:invite": "成员邀请",
  "system:dict": "字典管理",
  "system:log": "审计日志",
  "system:mail": "邮件服务",
  "system:notify": "通知提醒",
}

const actionLabels: Record<string, string> = {
  query: "查询",
  view: "查看",
  add: "新增",
  create: "新增",
  edit: "修改",
  update: "修改",
  delete: "删除",
  remove: "删除",
  in: "入库",
  out: "出库",
  upload: "上传",
  download: "下载",
  import: "导入",
  export: "导出",
  config: "配置",
  pay: "缴费",
  renew: "续费",
  status: "状态",
}

const actionOrder = [
  "query",
  "view",
  "add",
  "create",
  "edit",
  "update",
  "delete",
  "remove",
  "in",
  "out",
  "upload",
  "download",
  "import",
  "export",
  "pay",
  "renew",
  "status",
  "config",
]

function actionRank(permCode: string) {
  const parts = permCode.split(":")
  const last = parts[parts.length - 1] ?? ""
  const idx = actionOrder.indexOf(last)
  return idx === -1 ? 999 : idx
}

function getActionLabel(permission: PermissionVO, subName: string) {
  const parts = permission.permCode.split(":")
  if (parts.length >= 4) {
    return permission.permName
  }
  const actionKey = parts[parts.length - 1] ?? ""
  if (actionLabels[actionKey]) {
    return actionLabels[actionKey]
  }
  if (subName && permission.permName.startsWith(subName) && permission.permName.length > subName.length) {
    return permission.permName.slice(subName.length)
  }
  return permission.permName
}

type SubResourceGroup = {
  key: string
  label: string
  items: { permission: PermissionVO; actionLabel: string }[]
}

type ModuleGroup = {
  module: string
  label: string
  allIds: string[]
  subGroups: SubResourceGroup[]
}

export function RoleDialog({
  open,
  onOpenChange,
  role,
  permissions,
  onSaved,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  role: RoleVO | null
  permissions: PermissionVO[]
  onSaved: () => void
}) {
  const [roleCode, setRoleCode] = useState("")
  const [roleName, setRoleName] = useState("")
  const [dataScope, setDataScope] = useState("ALL")
  const [selected, setSelected] = useState<string[]>([])
  const [moduleFilter, setModuleFilter] = useState("")
  const [activeModule, setActiveModule] = useState("")
  const [submitting, setSubmitting] = useState(false)
  const editing = Boolean(role)

  const moduleGroups = useMemo<ModuleGroup[]>(() => {
    const byModule = new Map<string, PermissionVO[]>()
    for (const perm of permissions) {
      const list = byModule.get(perm.module) ?? []
      list.push(perm)
      byModule.set(perm.module, list)
    }

    return [...byModule.entries()].map(([module, items]) => {
      const subMap = new Map<string, PermissionVO[]>()
      for (const perm of items) {
        const parts = perm.permCode.split(":")
        const subKey = parts[1] ?? "default"
        const list = subMap.get(subKey) ?? []
        list.push(perm)
        subMap.set(subKey, list)
      }

      const subGroups: SubResourceGroup[] = [...subMap.entries()].map(([subKey, subItems]) => {
        const fullKey = `${module}:${subKey}`
        const label = subResourceLabels[fullKey] ?? subKey
        const sorted = [...subItems].sort((a, b) => actionRank(a.permCode) - actionRank(b.permCode))
        return {
          key: fullKey,
          label,
          items: sorted.map((permission) => ({
            permission,
            actionLabel: getActionLabel(permission, label),
          })),
        }
      })

      return {
        module,
        label: moduleLabels[module] ?? module,
        allIds: items.map((item) => item.id),
        subGroups,
      }
    })
  }, [permissions])

  const filteredModules = useMemo(() => {
    const q = moduleFilter.trim().toLowerCase()
    if (!q) return moduleGroups
    return moduleGroups.filter(
      (group) =>
        group.label.toLowerCase().includes(q) ||
        group.module.toLowerCase().includes(q) ||
        group.subGroups.some(
          (sub) =>
            sub.label.toLowerCase().includes(q) ||
            sub.items.some(
              (item) =>
                item.permission.permName.toLowerCase().includes(q) ||
                item.permission.permCode.toLowerCase().includes(q),
            ),
        ),
    )
  }, [moduleGroups, moduleFilter])

  useEffect(() => {
    if (!open) return
    setModuleFilter("")
    if (role) {
      setRoleCode(role.roleCode)
      setRoleName(role.roleName)
      setDataScope(role.dataScope)
      setSelected(role.permissionIds)
    } else {
      setRoleCode("")
      setRoleName("")
      setDataScope("ALL")
      setSelected([])
    }
  }, [open, role])

  useEffect(() => {
    if (!open) return
    if (filteredModules.length > 0 && !filteredModules.some((m) => m.module === activeModule)) {
      setActiveModule(filteredModules[0].module)
    }
  }, [open, filteredModules, activeModule])

  const selectedSet = useMemo(() => new Set(selected), [selected])

  const currentGroup = useMemo(
    () => filteredModules.find((group) => group.module === activeModule) ?? filteredModules[0] ?? null,
    [filteredModules, activeModule],
  )

  const toggleIds = (ids: string[], checked: boolean) => {
    setSelected((current) => {
      if (checked) {
        const next = new Set(current)
        for (const id of ids) next.add(id)
        return [...next]
      }
      const remove = new Set(ids)
      return current.filter((id) => !remove.has(id))
    })
  }

  const handleSubmit = async () => {
    if (!roleName.trim()) {
      toast.error("请输入角色名称")
      return
    }
    if (!editing && !roleCode.trim()) {
      toast.error("请输入角色编码")
      return
    }
    if (selected.length === 0) {
      toast.error("至少选择一个权限点")
      return
    }
    setSubmitting(true)
    try {
      if (editing && role) {
        await updateRole(role.id, {
          roleName: roleName.trim(),
          dataScope,
          permissionIds: selected,
        })
        toast.success("角色已更新")
      } else {
        await createRole({
          roleCode: roleCode.trim(),
          roleName: roleName.trim(),
          dataScope,
          permissionIds: selected,
        })
        toast.success("角色已创建")
      }
      onOpenChange(false)
      onSaved()
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="flex h-[min(46rem,calc(100dvh-2rem))] flex-col gap-0 overflow-hidden p-0 sm:max-w-4xl">
        <DialogHeader className="shrink-0 border-b border-border px-6 pt-5 pb-4">
          <DialogTitle className="flex items-center gap-2">
            <ShieldCheck className="size-4 text-primary" />
            {editing ? "编辑角色" : "新建角色"}
          </DialogTitle>
          <div className="mt-3 grid gap-3 sm:grid-cols-3">
            <div className="grid gap-1.5">
              <label className="text-[11px] font-medium text-muted-foreground">
                角色编码 <span className="text-destructive">*</span>
              </label>
              <Input
                value={roleCode}
                disabled={editing}
                onChange={(event) => setRoleCode(event.target.value.toUpperCase())}
                placeholder="EDITOR"
                className="h-8 text-[13px]"
              />
            </div>
            <div className="grid gap-1.5">
              <label className="text-[11px] font-medium text-muted-foreground">
                角色名称 <span className="text-destructive">*</span>
              </label>
              <Input
                value={roleName}
                onChange={(event) => setRoleName(event.target.value)}
                placeholder="编辑者"
                className="h-8 text-[13px]"
              />
            </div>
            <div className="grid gap-1.5">
              <label className="text-[11px] font-medium text-muted-foreground">数据范围</label>
              <Select value={dataScope} onValueChange={setDataScope}>
                <SelectTrigger className="h-8 w-full text-[13px]">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="ALL">ALL · 租户全部数据</SelectItem>
                  <SelectItem value="SELF">SELF · 仅本人数据</SelectItem>
                </SelectContent>
              </Select>
            </div>
          </div>
        </DialogHeader>

        <div className="flex min-h-0 flex-1 flex-col md:flex-row">
          <aside className="flex w-full shrink-0 flex-col border-b border-border bg-muted/20 md:w-[236px] md:border-r md:border-b-0">
            <div className="border-b border-border/80 p-2.5">
              <div className="relative">
                <Search className="pointer-events-none absolute top-1/2 left-2.5 size-3.5 -translate-y-1/2 text-muted-foreground" />
                <Input
                  value={moduleFilter}
                  onChange={(event) => setModuleFilter(event.target.value)}
                  placeholder="过滤模块或权限…"
                  className="h-8 bg-card pr-7 pl-8 text-[12px]"
                />
                {moduleFilter && (
                  <button
                    type="button"
                    onClick={() => setModuleFilter("")}
                    aria-label="清空搜索"
                    className="absolute top-1/2 right-2 -translate-y-1/2 text-muted-foreground hover:text-foreground"
                  >
                    <X className="size-3.5" />
                  </button>
                )}
              </div>
            </div>

            <div className="scrollbar-thin flex flex-1 gap-1 overflow-x-auto p-2 md:flex-col md:overflow-x-hidden md:overflow-y-auto">
              {filteredModules.length === 0 ? (
                <div className="px-3 py-6 text-center text-[12px] text-muted-foreground">
                  无匹配模块
                </div>
              ) : (
                filteredModules.map((group) => {
                  const selectedCount = group.allIds.filter((id) => selectedSet.has(id)).length
                  const totalCount = group.allIds.length
                  const allChecked = totalCount > 0 && selectedCount === totalCount
                  const isActive = currentGroup?.module === group.module
                  return (
                    <div
                      key={group.module}
                      role="button"
                      tabIndex={0}
                      onClick={() => setActiveModule(group.module)}
                      onKeyDown={(event) => {
                        if (event.key === "Enter" || event.key === " ") {
                          event.preventDefault()
                          setActiveModule(group.module)
                        }
                      }}
                      className={cn(
                        "group flex shrink-0 cursor-pointer items-center justify-between gap-2 rounded-lg px-2.5 py-2 text-[13px] transition-colors",
                        isActive
                          ? "bg-card font-medium text-foreground shadow-xs ring-1 ring-border"
                          : "text-muted-foreground hover:bg-muted/60 hover:text-foreground",
                      )}
                    >
                      <div className="flex min-w-0 items-center gap-2">
                        <Checkbox
                          checked={allChecked}
                          onClick={(event) => event.stopPropagation()}
                          onCheckedChange={(checked) => toggleIds(group.allIds, Boolean(checked))}
                          aria-label={`全选${group.label}模块`}
                        />
                        <span className="truncate">{group.label}</span>
                      </div>
                      <Badge
                        variant={selectedCount > 0 ? "default" : "muted"}
                        className="num shrink-0 px-1.5 py-0 text-[10px]"
                      >
                        {selectedCount}/{totalCount}
                      </Badge>
                    </div>
                  )
                })
              )}
            </div>
          </aside>

          <section className="flex min-h-0 flex-1 flex-col bg-background/40">
            {currentGroup ? (
              <>
                <div className="flex shrink-0 items-center justify-between border-b border-border bg-card/60 px-5 py-3">
                  <div className="flex items-center gap-2">
                    <span className="text-[14px] font-semibold text-foreground">
                      {currentGroup.label}模块
                    </span>
                    <span className="num text-[12px] text-muted-foreground">
                      已选 {currentGroup.allIds.filter((id) => selectedSet.has(id)).length} /{" "}
                      {currentGroup.allIds.length}
                    </span>
                  </div>
                  <div className="flex items-center gap-1.5">
                    {(() => {
                      const allChecked = currentGroup.allIds.every((id) => selectedSet.has(id))
                      return (
                        <Button
                          type="button"
                          variant="outline"
                          size="sm"
                          className="h-7 px-2.5 text-[12px]"
                          onClick={() => toggleIds(currentGroup.allIds, !allChecked)}
                        >
                          {allChecked ? "取消全选本模块" : "全选本模块"}
                        </Button>
                      )
                    })()}
                  </div>
                </div>

                <div className="scrollbar-thin flex-1 overflow-y-auto p-4">
                  <div className="grid gap-2.5">
                    {currentGroup.subGroups.map((sub) => {
                      const subIds = sub.items.map((item) => item.permission.id)
                      const subAllChecked = subIds.length > 0 && subIds.every((id) => selectedSet.has(id))
                      return (
                        <div
                          key={sub.key}
                          className="flex flex-col gap-3 rounded-lg border border-border bg-card px-4 py-3 sm:flex-row sm:items-center"
                        >
                          <label className="flex w-36 shrink-0 cursor-pointer items-center gap-2 text-[13px] font-medium text-foreground">
                            <Checkbox
                              checked={subAllChecked}
                              onCheckedChange={(checked) => toggleIds(subIds, Boolean(checked))}
                            />
                            <span className="truncate">{sub.label}</span>
                          </label>
                          <div className="flex flex-1 flex-wrap items-center gap-x-5 gap-y-2 border-t border-border/60 pt-2.5 sm:border-t-0 sm:border-l sm:pt-0 sm:pl-4">
                            {sub.items.map(({ permission, actionLabel }) => (
                              <label
                                key={permission.id}
                                className="inline-flex cursor-pointer items-center gap-1.5 text-[12px] text-foreground/90 select-none hover:text-primary"
                                title={permission.permCode}
                              >
                                <Checkbox
                                  checked={selectedSet.has(permission.id)}
                                  onCheckedChange={(checked) =>
                                    toggleIds([permission.id], Boolean(checked))
                                  }
                                />
                                <span>{actionLabel}</span>
                              </label>
                            ))}
                          </div>
                        </div>
                      )
                    })}
                  </div>
                </div>
              </>
            ) : (
              <div className="flex flex-1 items-center justify-center text-[13px] text-muted-foreground">
                暂无匹配的权限模块
              </div>
            )}
          </section>
        </div>

        <DialogFooter className="shrink-0 flex-row items-center justify-between border-t border-border bg-muted/20 px-6 py-3.5 sm:justify-between">
          <div className="flex items-center gap-2.5 text-[12px] text-muted-foreground">
            <span>
              累计已选 <strong className="num font-semibold text-foreground">{selected.length}</strong> /{" "}
              <span className="num">{permissions.length}</span> 个权限点
            </span>
            {selected.length > 0 && (
              <button
                type="button"
                onClick={() => setSelected([])}
                className="text-[11px] text-muted-foreground underline-offset-2 hover:text-destructive hover:underline"
              >
                清空已选
              </button>
            )}
          </div>
          <div className="flex items-center gap-2">
            <Button variant="outline" onClick={() => onOpenChange(false)}>
              取消
            </Button>
            <Button onClick={() => void handleSubmit()} disabled={submitting}>
              {submitting ? "保存中…" : editing ? "保存角色" : "创建角色"}
            </Button>
          </div>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}

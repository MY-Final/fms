import { useEffect, useMemo, useState } from "react"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import {
  Check,
  Copy,
  Link2,
  MoreHorizontal,
  Plus,
  Shield,
  ShieldCheck,
  Trash2,
  UserPlus,
  Users,
} from "lucide-react"
import { toast } from "sonner"

import {
  addMember,
  createInvite,
  createRole,
  deleteRole,
  fetchInvites,
  fetchMembers,
  fetchPermissions,
  fetchRoles,
  removeMember,
  revokeInvite,
  updateMemberRoles,
  updateRole,
} from "@/api/system"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card } from "@/components/ui/card"
import { Checkbox } from "@/components/ui/checkbox"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"
import { Field, FormGrid } from "@/components/shared/form"
import { Input } from "@/components/ui/input"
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
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { Textarea } from "@/components/ui/textarea"
import { useConfirm } from "@/components/shared/confirm-dialog"
import { EmptyState } from "@/components/shared/empty-state"
import { PageHeader } from "@/components/shared/page-header"
import { SummaryStrip } from "@/components/shared/summary-strip"
import { useAuth } from "@/lib/auth"
import { permissionCodes } from "@/lib/constants"
import { formatDateTime } from "@/lib/format"
import type { InviteVO, MemberVO, PermissionVO, RoleVO } from "@/types/system"

const moduleLabels: Record<string, string> = {
  asset: "资产",
  system: "系统",
  subscription: "订阅",
  note: "笔记",
  calendar: "日程",
  shopping: "购物",
  bill: "账单",
  relay: "中转",
}

export function MembersPage() {
  const { user, hasPermission } = useAuth()
  const confirm = useConfirm()
  const queryClient = useQueryClient()
  const [tab, setTab] = useState("members")
  const [memberDialogOpen, setMemberDialogOpen] = useState(false)
  const [rolesDialogMember, setRolesDialogMember] = useState<MemberVO | null>(null)
  const [roleDialogOpen, setRoleDialogOpen] = useState(false)
  const [editingRole, setEditingRole] = useState<RoleVO | null>(null)
  const [inviteDialogOpen, setInviteDialogOpen] = useState(false)

  const canMemberAdd = hasPermission(permissionCodes.memberAdd)
  const canMemberEdit = hasPermission(permissionCodes.memberEdit)
  const canMemberDelete = hasPermission(permissionCodes.memberDelete)
  const canRoleAdd = hasPermission(permissionCodes.roleAdd)
  const canRoleEdit = hasPermission(permissionCodes.roleEdit)
  const canRoleDelete = hasPermission(permissionCodes.roleDelete)
  const canInvite = hasPermission(permissionCodes.memberAdd)

  const membersQuery = useQuery({ queryKey: ["members"], queryFn: fetchMembers })
  const rolesQuery = useQuery({ queryKey: ["roles"], queryFn: fetchRoles })
  const permissionsQuery = useQuery({
    queryKey: ["permissions"],
    queryFn: fetchPermissions,
    enabled: hasPermission(permissionCodes.roleQuery),
  })
  const invitesQuery = useQuery({
    queryKey: ["invites"],
    queryFn: fetchInvites,
    enabled: hasPermission(permissionCodes.memberQuery),
  })

  const members = membersQuery.data ?? []
  const roles = rolesQuery.data ?? []
  const permissions = permissionsQuery.data ?? []
  const invites = invitesQuery.data ?? []

  const refresh = () => {
    void queryClient.invalidateQueries({ queryKey: ["members"] })
    void queryClient.invalidateQueries({ queryKey: ["roles"] })
    void queryClient.invalidateQueries({ queryKey: ["permissions"] })
    void queryClient.invalidateQueries({ queryKey: ["invites"] })
  }

  const removeMutation = useMutation({
    mutationFn: removeMember,
    onSuccess: () => {
      toast.success("成员已移除")
      refresh()
    },
  })
  const deleteRoleMutation = useMutation({
    mutationFn: deleteRole,
    onSuccess: () => {
      toast.success("角色已删除")
      refresh()
    },
  })
  const revokeMutation = useMutation({
    mutationFn: revokeInvite,
    onSuccess: () => {
      toast.success("邀请已撤销")
      refresh()
    },
  })

  const handleRemove = async (member: MemberVO) => {
    const ok = await confirm({
      title: `移除成员「${member.nickname || member.username}」？`,
      description: "成员会从当前空间移除，账号本身不会被删除。",
      confirmText: "移除成员",
    })
    if (ok) removeMutation.mutate(member.userId)
  }

  const handleDeleteRole = async (role: RoleVO) => {
    const ok = await confirm({
      title: `删除角色「${role.roleName}」？`,
      description: "角色仍被成员使用时无法删除。",
      confirmText: "删除角色",
    })
    if (ok) deleteRoleMutation.mutate(role.id)
  }

  const handleRevoke = async (invite: InviteVO) => {
    const ok = await confirm({
      title: "撤销这个邀请？",
      description: `邀请码 ${invite.inviteCode} 会立即失效。`,
      confirmText: "撤销邀请",
    })
    if (ok) revokeMutation.mutate(invite.id)
  }

  const copyInvite = async (invite: InviteVO) => {
    const link = `${window.location.origin}/invite/${invite.inviteCode}`
    try {
      await navigator.clipboard.writeText(link)
      toast.success("邀请链接已复制")
    } catch {
      toast.error("复制失败，请手动复制邀请码")
    }
  }

  return (
    <div className="grid gap-5">
      <PageHeader
        title="成员与角色"
        description="账号可加入多个空间；角色决定操作权限和数据范围，所有者身份只由租户决定。"
        actions={
          <>
            {canInvite && tab === "invites" && (
              <Button size="sm" onClick={() => setInviteDialogOpen(true)}>
                <Link2 /> 创建邀请
              </Button>
            )}
            {canRoleAdd && tab === "roles" && (
              <Button size="sm" onClick={() => { setEditingRole(null); setRoleDialogOpen(true) }}>
                <Plus /> 新建角色
              </Button>
            )}
            {canMemberAdd && tab === "members" && (
              <Button size="sm" onClick={() => setMemberDialogOpen(true)}>
                <UserPlus /> 添加成员
              </Button>
            )}
          </>
        }
      />

      <SummaryStrip
        items={[
          { label: "成员", value: members.length, hint: "当前空间账号数", icon: Users },
          { label: "角色", value: roles.length, hint: `${roles.filter((role) => !role.system).length} 个自定义`, icon: Shield },
          { label: "内置角色", value: roles.filter((role) => role.system).length, hint: "OWNER / ADMIN / MEMBER / VIEWER", icon: ShieldCheck },
          { label: "有效邀请", value: invites.filter((invite) => invite.status === 1).length, hint: `共 ${invites.length} 条`, icon: Link2 },
        ]}
      />

      <Card className="gap-0 py-0">
        <Tabs value={tab} onValueChange={setTab} className="gap-0">
          <div className="border-b border-border p-4">
            <TabsList>
              <TabsTrigger value="members">
                <Users className="size-3.5" /> 成员
              </TabsTrigger>
              <TabsTrigger value="roles">
                <Shield className="size-3.5" /> 角色
              </TabsTrigger>
              <TabsTrigger value="invites">
                <Link2 className="size-3.5" /> 邀请
              </TabsTrigger>
            </TabsList>
          </div>

          <TabsContent value="members" className="m-0">
            {membersQuery.isLoading ? (
              <LoadingRows />
            ) : members.length === 0 ? (
              <EmptyState icon={Users} title="还没有成员" description="添加账号加入当前空间。" />
            ) : (
              <Table>
                <TableHeader>
                  <TableRow className="hover:bg-transparent">
                    <TableHead className="pl-4">成员</TableHead>
                    <TableHead>租户内昵称</TableHead>
                    <TableHead>角色</TableHead>
                    <TableHead>加入时间</TableHead>
                    <TableHead>状态</TableHead>
                    <TableHead className="w-12 pr-4 text-right">操作</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {members.map((member) => {
                    const isOwner = roles.some(
                      (role) => role.roleCode === "OWNER" && member.roles.some((item) => item.roleId === role.id),
                    )
                    const isSelf = member.userId === user?.userId
                    return (
                      <TableRow key={member.userId}>
                        <TableCell className="pl-4">
                          <div className="flex items-center gap-2.5">
                            <span className="flex size-8 items-center justify-center rounded-full bg-primary/10 text-[11px] font-semibold text-primary">
                              {(member.nickname || member.username).slice(0, 1).toUpperCase()}
                            </span>
                            <div className="min-w-0">
                              <div className="truncate text-[13px] font-medium">{member.nickname || member.username}</div>
                              <div className="truncate text-[10px] text-muted-foreground">@{member.username}</div>
                            </div>
                          </div>
                        </TableCell>
                        <TableCell>{member.nicknameInTenant || "—"}</TableCell>
                        <TableCell>
                          <div className="flex flex-wrap gap-1">
                            {member.roles.length === 0 && <span className="text-[11px] text-muted-foreground">无角色</span>}
                            {member.roles.map((role) => (
                              <Badge key={role.roleId} variant={role.roleCode === "OWNER" ? "default" : "secondary"}>
                                {role.roleName}
                              </Badge>
                            ))}
                          </div>
                        </TableCell>
                        <TableCell>{formatDateTime(member.joinTime)}</TableCell>
                        <TableCell>
                          <Badge variant={member.status === 1 ? "success" : "muted"}>
                            {member.status === 1 ? "正常" : "停用"}
                          </Badge>
                        </TableCell>
                        <TableCell className="pr-4 text-right">
                          <DropdownMenu>
                            <DropdownMenuTrigger asChild>
                              <Button variant="ghost" size="icon-sm" aria-label="成员操作">
                                <MoreHorizontal />
                              </Button>
                            </DropdownMenuTrigger>
                            <DropdownMenuContent align="end">
                              {canMemberEdit && !isOwner && (
                                <DropdownMenuItem onSelect={() => setRolesDialogMember(member)}>
                                  <Shield /> 调整角色
                                </DropdownMenuItem>
                              )}
                              {canMemberDelete && !isOwner && !isSelf && (
                                <>
                                  <DropdownMenuSeparator />
                                  <DropdownMenuItem variant="destructive" onSelect={() => void handleRemove(member)}>
                                    <Trash2 /> 移除成员
                                  </DropdownMenuItem>
                                </>
                              )}
                            </DropdownMenuContent>
                          </DropdownMenu>
                        </TableCell>
                      </TableRow>
                    )
                  })}
                </TableBody>
              </Table>
            )}
          </TabsContent>

          <TabsContent value="roles" className="m-0">
            {rolesQuery.isLoading ? (
              <LoadingRows />
            ) : roles.length === 0 ? (
              <EmptyState icon={Shield} title="还没有角色" description="内置角色应该在租户初始化时自动创建。" />
            ) : (
              <div className="grid gap-3 p-4 lg:grid-cols-2">
                {roles.map((role) => (
                  <div key={role.id} className="rounded-xl border border-border bg-card p-4">
                    <div className="flex items-start justify-between gap-2">
                      <div>
                        <div className="flex flex-wrap items-center gap-2">
                          <span className="text-[14px] font-semibold">{role.roleName}</span>
                          <Badge variant={role.system ? "secondary" : "info"}>
                            {role.system ? "内置" : "自定义"}
                          </Badge>
                          <Badge variant="outline">{role.dataScope}</Badge>
                        </div>
                        <div className="mt-1 font-mono text-[10px] text-muted-foreground">{role.roleCode}</div>
                      </div>
                      {canRoleEdit && !role.system && (
                        <DropdownMenu>
                          <DropdownMenuTrigger asChild>
                            <Button variant="ghost" size="icon-sm">
                              <MoreHorizontal />
                            </Button>
                          </DropdownMenuTrigger>
                          <DropdownMenuContent align="end">
                            <DropdownMenuItem onSelect={() => { setEditingRole(role); setRoleDialogOpen(true) }}>
                              <Shield /> 编辑角色
                            </DropdownMenuItem>
                            {canRoleDelete && (
                              <>
                                <DropdownMenuSeparator />
                                <DropdownMenuItem variant="destructive" onSelect={() => void handleDeleteRole(role)}>
                                  <Trash2 /> 删除角色
                                </DropdownMenuItem>
                              </>
                            )}
                          </DropdownMenuContent>
                        </DropdownMenu>
                      )}
                    </div>
                    <div className="mt-3 flex items-center gap-4 text-[11px] text-muted-foreground">
                      <span>{role.memberCount} 位成员</span>
                      <span>{role.permissionIds.length} 个权限点</span>
                      <span>状态 {role.status === 1 ? "启用" : "停用"}</span>
                    </div>
                    <div className="mt-2 flex flex-wrap gap-1">
                      {role.permissionCodes.slice(0, 8).map((code) => (
                        <span key={code} className="rounded bg-muted px-1.5 py-0.5 font-mono text-[9px] text-muted-foreground">
                          {code}
                        </span>
                      ))}
                      {role.permissionCodes.length > 8 && (
                        <span className="text-[9px] text-muted-foreground">+{role.permissionCodes.length - 8}</span>
                      )}
                    </div>
                  </div>
                ))}
              </div>
            )}
          </TabsContent>

          <TabsContent value="invites" className="m-0">
            {invitesQuery.isLoading ? (
              <LoadingRows />
            ) : invites.length === 0 ? (
              <EmptyState
                icon={Link2}
                title="还没有邀请"
                description="创建邀请链接，让对方注册或登录后加入当前空间。"
                action={
                  canInvite ? (
                    <Button size="sm" onClick={() => setInviteDialogOpen(true)}>
                      <Plus /> 创建邀请
                    </Button>
                  ) : undefined
                }
              />
            ) : (
              <Table>
                <TableHeader>
                  <TableRow className="hover:bg-transparent">
                    <TableHead className="pl-4">邀请码</TableHead>
                    <TableHead>角色</TableHead>
                    <TableHead>使用情况</TableHead>
                    <TableHead>有效期</TableHead>
                    <TableHead>状态</TableHead>
                    <TableHead className="w-20 pr-4 text-right">操作</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {invites.map((invite) => (
                    <TableRow key={invite.id}>
                      <TableCell className="pl-4">
                        <div className="flex items-center gap-2">
                          <span className="font-mono text-[12px] font-medium">{invite.inviteCode}</span>
                          <Button variant="ghost" size="icon-sm" title="复制邀请链接" onClick={() => void copyInvite(invite)}>
                            <Copy />
                          </Button>
                        </div>
                      </TableCell>
                      <TableCell>{invite.roleName ?? "—"}</TableCell>
                      <TableCell className="num">
                        {invite.usedCount} / {invite.maxUses}
                      </TableCell>
                      <TableCell>{formatDateTime(invite.expireTime)}</TableCell>
                      <TableCell>
                        <Badge variant={invite.status === 1 ? "success" : "muted"}>
                          {invite.status === 1 ? "有效" : "已撤销"}
                        </Badge>
                      </TableCell>
                      <TableCell className="pr-4 text-right">
                        {canMemberDelete && invite.status === 1 && (
                          <Button
                            variant="ghost"
                            size="icon-sm"
                            className="text-muted-foreground hover:text-destructive"
                            title="撤销"
                            onClick={() => void handleRevoke(invite)}
                          >
                            <Trash2 />
                          </Button>
                        )}
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            )}
          </TabsContent>
        </Tabs>
      </Card>

      <AddMemberDialog
        open={memberDialogOpen}
        onOpenChange={setMemberDialogOpen}
        roles={roles}
        onSaved={refresh}
      />
      <MemberRolesDialog
        open={Boolean(rolesDialogMember)}
        onOpenChange={(open) => (!open ? setRolesDialogMember(null) : undefined)}
        member={rolesDialogMember}
        roles={roles}
        onSaved={refresh}
      />
      <RoleDialog
        open={roleDialogOpen}
        onOpenChange={(open) => {
          setRoleDialogOpen(open)
          if (!open) setEditingRole(null)
        }}
        role={editingRole}
        permissions={permissions}
        onSaved={refresh}
      />
      <InviteCreateDialog
        open={inviteDialogOpen}
        onOpenChange={setInviteDialogOpen}
        roles={roles}
        onSaved={refresh}
      />
    </div>
  )
}

function LoadingRows() {
  return (
    <div className="grid gap-2 p-4">
      {Array.from({ length: 5 }).map((_, index) => (
        <Skeleton key={index} className="h-11 w-full" />
      ))}
    </div>
  )
}

function AddMemberDialog({
  open,
  onOpenChange,
  roles,
  onSaved,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  roles: RoleVO[]
  onSaved: () => void
}) {
  const [username, setUsername] = useState("")
  const [nickname, setNickname] = useState("")
  const [roleIds, setRoleIds] = useState<string[]>([])
  const [submitting, setSubmitting] = useState(false)
  const assignable = roles.filter((role) => role.roleCode !== "OWNER" && role.status === 1)

  useEffect(() => {
    if (!open) return
    setUsername("")
    setNickname("")
    setRoleIds([])
  }, [open])

  const handleSubmit = async () => {
    if (!username.trim()) {
      toast.error("请输入账号")
      return
    }
    if (roleIds.length === 0) {
      toast.error("至少选择一个角色")
      return
    }
    setSubmitting(true)
    try {
      await addMember({ username: username.trim(), nicknameInTenant: nickname.trim() || undefined, roleIds })
      toast.success("成员已添加")
      onOpenChange(false)
      onSaved()
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>添加成员</DialogTitle>
          <DialogDescription>按已注册账号添加，必须至少分配一个角色；OWNER 不能被直接分配。</DialogDescription>
        </DialogHeader>
        <div className="grid gap-4">
          <Field label="账号" required>
            <Input autoFocus value={username} onChange={(event) => setUsername(event.target.value)} placeholder="已注册的用户名" />
          </Field>
          <Field label="租户内昵称">
            <Input value={nickname} onChange={(event) => setNickname(event.target.value)} placeholder="可选" />
          </Field>
          <Field label="角色" required>
            <div className="grid gap-2 rounded-lg border border-border p-3">
              {assignable.map((role) => (
                <label key={role.id} className="flex items-center gap-2 text-[13px]">
                  <Checkbox
                    checked={roleIds.includes(role.id)}
                    onCheckedChange={(checked) =>
                      setRoleIds((current) =>
                        checked ? [...current, role.id] : current.filter((id) => id !== role.id),
                      )
                    }
                  />
                  {role.roleName}
                  <span className="text-[10px] text-muted-foreground">{role.roleCode}</span>
                </label>
              ))}
            </div>
          </Field>
        </div>
        <DialogFooter>
          <Button variant="outline" onClick={() => onOpenChange(false)}>
            取消
          </Button>
          <Button onClick={() => void handleSubmit()} disabled={submitting}>
            {submitting ? "添加中…" : "添加成员"}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}

function MemberRolesDialog({
  open,
  onOpenChange,
  member,
  roles,
  onSaved,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  member: MemberVO | null
  roles: RoleVO[]
  onSaved: () => void
}) {
  const [roleIds, setRoleIds] = useState<string[]>([])
  const [submitting, setSubmitting] = useState(false)
  const assignable = roles.filter((role) => role.roleCode !== "OWNER" && role.status === 1)

  useEffect(() => {
    if (open && member) setRoleIds(member.roles.map((role) => role.roleId))
  }, [open, member])

  const handleSubmit = async () => {
    if (!member) return
    if (roleIds.length === 0) {
      toast.error("至少选择一个角色")
      return
    }
    setSubmitting(true)
    try {
      await updateMemberRoles(member.userId, roleIds)
      toast.success("成员角色已更新")
      onOpenChange(false)
      onSaved()
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>调整成员角色</DialogTitle>
          <DialogDescription>
            {member ? `${member.nickname || member.username} · 全量覆盖角色` : ""}
          </DialogDescription>
        </DialogHeader>
        <div className="grid gap-2 rounded-lg border border-border p-3">
          {assignable.map((role) => (
            <label key={role.id} className="flex items-center gap-2 text-[13px]">
              <Checkbox
                checked={roleIds.includes(role.id)}
                onCheckedChange={(checked) =>
                  setRoleIds((current) =>
                    checked ? [...current, role.id] : current.filter((id) => id !== role.id),
                  )
                }
              />
              {role.roleName}
              <span className="text-[10px] text-muted-foreground">{role.roleCode}</span>
            </label>
          ))}
        </div>
        <DialogFooter>
          <Button variant="outline" onClick={() => onOpenChange(false)}>
            取消
          </Button>
          <Button onClick={() => void handleSubmit()} disabled={submitting}>
            {submitting ? "保存中…" : "保存角色"}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}

function RoleDialog({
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
  const [submitting, setSubmitting] = useState(false)
  const editing = Boolean(role)

  useEffect(() => {
    if (!open) return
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

  const grouped = useMemo(() => {
    const map = new Map<string, PermissionVO[]>()
    for (const permission of permissions) {
      const list = map.get(permission.module) ?? []
      list.push(permission)
      map.set(permission.module, list)
    }
    return [...map.entries()]
  }, [permissions])

  const toggle = (id: string, checked: boolean) => {
    setSelected((current) => (checked ? [...new Set([...current, id])] : current.filter((value) => value !== id)))
  }

  const toggleModule = (items: PermissionVO[], checked: boolean) => {
    setSelected((current) => {
      const ids = items.map((item) => item.id)
      return checked ? [...new Set([...current, ...ids])] : current.filter((id) => !ids.includes(id))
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
      <DialogContent className="max-h-[calc(100dvh-2rem)] overflow-y-auto sm:max-w-2xl">
        <DialogHeader>
          <DialogTitle>{editing ? "编辑角色" : "新建角色"}</DialogTitle>
          <DialogDescription>内置角色只读；自定义角色可以全量覆盖权限点。</DialogDescription>
        </DialogHeader>
        <div className="grid gap-4">
          <FormGrid>
            <Field label="角色编码" required>
              <Input
                value={roleCode}
                disabled={editing}
                onChange={(event) => setRoleCode(event.target.value.toUpperCase())}
                placeholder="EDITOR"
              />
            </Field>
            <Field label="角色名称" required>
              <Input value={roleName} onChange={(event) => setRoleName(event.target.value)} placeholder="编辑者" />
            </Field>
            <Field label="数据范围">
              <Select value={dataScope} onValueChange={setDataScope}>
                <SelectTrigger className="w-full">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="ALL">ALL · 租户全部数据</SelectItem>
                  <SelectItem value="SELF">SELF · 仅本人数据</SelectItem>
                </SelectContent>
              </Select>
            </Field>
          </FormGrid>

          <div className="grid gap-3">
            {grouped.map(([module, items]) => {
              const all = items.every((item) => selected.includes(item.id))
              return (
                <div key={module} className="rounded-lg border border-border p-3">
                  <div className="mb-2 flex items-center justify-between">
                    <div className="text-[12px] font-semibold">{moduleLabels[module] ?? module}</div>
                    <label className="flex items-center gap-1.5 text-[10px] text-muted-foreground">
                      <Checkbox checked={all} onCheckedChange={(checked) => toggleModule(items, Boolean(checked))} />
                      全选
                    </label>
                  </div>
                  <div className="grid gap-1.5 sm:grid-cols-2">
                    {items.map((permission) => (
                      <label key={permission.id} className="flex items-center gap-2 text-[12px]">
                        <Checkbox
                          checked={selected.includes(permission.id)}
                          onCheckedChange={(checked) => toggle(permission.id, Boolean(checked))}
                        />
                        <span className="truncate">{permission.permName}</span>
                        <span className="ml-auto shrink-0 font-mono text-[9px] text-muted-foreground">
                          {permission.permCode}
                        </span>
                      </label>
                    ))}
                  </div>
                </div>
              )
            })}
          </div>
        </div>
        <DialogFooter>
          <Button variant="outline" onClick={() => onOpenChange(false)}>
            取消
          </Button>
          <Button onClick={() => void handleSubmit()} disabled={submitting}>
            {submitting ? "保存中…" : editing ? "保存角色" : "创建角色"}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}

function InviteCreateDialog({
  open,
  onOpenChange,
  roles,
  onSaved,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  roles: RoleVO[]
  onSaved: () => void
}) {
  const [roleId, setRoleId] = useState("")
  const [expireDays, setExpireDays] = useState("7")
  const [maxUses, setMaxUses] = useState("1")
  const [submitting, setSubmitting] = useState(false)
  const assignable = roles.filter((role) => role.roleCode !== "OWNER" && role.status === 1)

  useEffect(() => {
    if (!open) return
    setRoleId("")
    setExpireDays("7")
    setMaxUses("1")
  }, [open])

  const handleSubmit = async () => {
    if (!roleId) {
      toast.error("请选择邀请角色")
      return
    }
    setSubmitting(true)
    try {
      const code = await createInvite({
        roleId,
        expireDays: Number(expireDays) || 7,
        maxUses: Number(maxUses) || 1,
      })
      await navigator.clipboard.writeText(`${window.location.origin}/invite/${code}`).catch(() => undefined)
      toast.success(`邀请已创建：${code}，链接已尝试复制`)
      onOpenChange(false)
      onSaved()
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>创建邀请</DialogTitle>
          <DialogDescription>邀请只能授予普通角色，OWNER 不能通过邀请获得。</DialogDescription>
        </DialogHeader>
        <div className="grid gap-4">
          <Field label="邀请角色" required>
            <Select value={roleId} onValueChange={setRoleId}>
              <SelectTrigger className="w-full">
                <SelectValue placeholder="选择角色" />
              </SelectTrigger>
              <SelectContent>
                {assignable.map((role) => (
                  <SelectItem key={role.id} value={role.id}>
                    {role.roleName} · {role.roleCode}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </Field>
          <FormGrid>
            <Field label="有效期（天）">
              <Input
                type="number"
                min={1}
                max={30}
                value={expireDays}
                onChange={(event) => setExpireDays(event.target.value)}
              />
            </Field>
            <Field label="最大使用次数">
              <Input
                type="number"
                min={1}
                max={100}
                value={maxUses}
                onChange={(event) => setMaxUses(event.target.value)}
              />
            </Field>
          </FormGrid>
        </div>
        <DialogFooter>
          <Button variant="outline" onClick={() => onOpenChange(false)}>
            取消
          </Button>
          <Button onClick={() => void handleSubmit()} disabled={submitting}>
            {submitting ? "创建中…" : "创建邀请"}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}

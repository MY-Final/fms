import { useEffect, useState } from "react"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import {
  Check,
  Copy,
  Crown,
  ExternalLink,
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
  deleteRole,
  fetchInvites,
  fetchMembers,
  fetchPermissions,
  fetchRoles,
  removeMember,
  revokeInvite,
  transferOwner,
  updateMemberRoles,
} from "@/api/system"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card } from "@/components/ui/card"
import { Checkbox } from "@/components/ui/checkbox"
import {
  Dialog,
  DialogContent,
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
import { QueryErrorState } from "@/components/shared/query-error-state"
import { SummaryStrip } from "@/components/shared/summary-strip"
import { RoleDialog } from "@/pages/members/role-dialog"
import { useAuth } from "@/lib/auth"
import { permissionCodes } from "@/lib/constants"
import { formatDateTime } from "@/lib/format"
import type { InviteVO, MemberVO, PermissionVO, RoleVO } from "@/types/system"

export function MembersPage() {
  const { user, hasPermission, refresh: refreshSession } = useAuth()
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
    void queryClient.invalidateQueries({ queryKey: ["my-tenants"] })
  }

  const refreshWithSession = async () => {
    refresh()
    await refreshSession()
  }

  const removeMutation = useMutation({
    mutationFn: removeMember,
    onSuccess: () => {
      toast.success("成员已移除")
      refresh()
    },
  })
  const transferMutation = useMutation({
    mutationFn: (userId: string) => transferOwner(userId),
    onSuccess: async () => {
      toast.success("所有权已转让")
      refresh()
      // 当前用户角色已变化，刷新会话里的权限
      await refreshSession()
    },
  })
  const handleTransfer = async (member: MemberVO) => {
    const ok = await confirm({
      title: `把空间所有权转让给「${member.nickname || member.username}」？`,
      description: "转让后你会降为管理员，对方获得所有者权限，操作立即生效。",
      confirmText: "确认转让",
    })
    if (ok) transferMutation.mutate(member.userId)
  }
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

      {(membersQuery.isError || rolesQuery.isError || invitesQuery.isError) && (
        <QueryErrorState
          compact
          title={membersQuery.isError ? "成员列表加载失败" : rolesQuery.isError ? "角色列表加载失败" : "邀请列表加载失败"}
          onRetry={() => {
            if (membersQuery.isError) void membersQuery.refetch()
            if (rolesQuery.isError) void rolesQuery.refetch()
            if (invitesQuery.isError) void invitesQuery.refetch()
          }}
        />
      )}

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
            ) : membersQuery.isError && !membersQuery.data ? (
              <QueryErrorState title="成员列表加载失败" onRetry={() => void membersQuery.refetch()} />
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
                    const canManage = !isOwner && (canMemberEdit || (canMemberDelete && !isSelf))
                    const isCurrentOwner = user?.roles.includes("OWNER") ?? false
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
                          {canManage && (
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
                                {isCurrentOwner && !isOwner && !isSelf && (
                                  <>
                                    <DropdownMenuSeparator />
                                    <DropdownMenuItem onSelect={() => void handleTransfer(member)}>
                                      <Crown /> 转让所有权
                                    </DropdownMenuItem>
                                  </>
                                )}
                              </DropdownMenuContent>
                            </DropdownMenu>
                          )}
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
            ) : rolesQuery.isError && !rolesQuery.data ? (
              <QueryErrorState title="角色列表加载失败" onRetry={() => void rolesQuery.refetch()} />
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
                  </div>
                ))}
              </div>
            )}
          </TabsContent>

          <TabsContent value="invites" className="m-0">
            {invitesQuery.isLoading ? (
              <LoadingRows />
            ) : invitesQuery.isError && !invitesQuery.data ? (
              <QueryErrorState title="邀请列表加载失败" onRetry={() => void invitesQuery.refetch()} />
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
                    <TableHead className="pl-4">邀请码 / 链接</TableHead>
                    <TableHead>角色</TableHead>
                    <TableHead>使用情况</TableHead>
                    <TableHead>有效期</TableHead>
                    <TableHead>状态</TableHead>
                    <TableHead className="w-20 pr-4 text-right">操作</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {invites.map((invite) => {
                    const invitePath = `/invite/${invite.inviteCode}`
                    const inviteUrl = `${window.location.origin}${invitePath}`
                    return (
                    <TableRow key={invite.id}>
                      <TableCell className="pl-4">
                        <div className="flex flex-col gap-0.5">
                          <div className="flex items-center gap-1.5">
                            <span className="font-mono text-[12px] font-medium">{invite.inviteCode}</span>
                            <Button
                              variant="ghost"
                              size="icon-sm"
                              title="复制当前域名邀请链接"
                              onClick={() => void copyInvite(invite)}
                            >
                              <Copy />
                            </Button>
                            <Button
                              variant="ghost"
                              size="icon-sm"
                              title="新窗口预览邀请页"
                              asChild
                            >
                              <a href={invitePath} target="_blank" rel="noreferrer">
                                <ExternalLink />
                              </a>
                            </Button>
                          </div>
                          <a
                            href={invitePath}
                            target="_blank"
                            rel="noreferrer"
                            className="max-w-[280px] truncate font-mono text-[11px] text-muted-foreground hover:text-primary hover:underline"
                            title={inviteUrl}
                          >
                            {inviteUrl}
                          </a>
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
                    )
                  })}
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
        onSaved={refreshWithSession}
      />
      <RoleDialog
        open={roleDialogOpen}
        onOpenChange={(open) => {
          setRoleDialogOpen(open)
          if (!open) setEditingRole(null)
        }}
        role={editingRole}
        permissions={permissions}
        onSaved={refreshWithSession}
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

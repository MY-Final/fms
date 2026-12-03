import { useEffect, useMemo, useState } from "react"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import DOMPurify from "dompurify"
import { marked } from "marked"
import { Columns2, Eye, MoreHorizontal, NotebookPen, Pencil, Pin, Plus, Trash2 } from "lucide-react"
import { useSearchParams } from "react-router-dom"
import { toast } from "sonner"

import { createNote, deleteNote, fetchNotes, setNotePinned, updateNote } from "@/api/note"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card } from "@/components/ui/card"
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
import { Input } from "@/components/ui/input"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { NoteCardSkeleton } from "@/components/ui/skeleton"
import { Switch } from "@/components/ui/switch"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { Textarea } from "@/components/ui/textarea"
import { useConfirm } from "@/components/shared/confirm-dialog"
import { EmptyState } from "@/components/shared/empty-state"
import { PageHeader } from "@/components/shared/page-header"
import { QueryErrorState } from "@/components/shared/query-error-state"
import { SearchInput } from "@/components/shared/search-input"
import { createPresetDateRange, DateRangePicker, type DateRangeValue } from "@/components/shared/date-range-picker"
import { TablePagination } from "@/components/shared/table-pagination"
import { useAuth } from "@/lib/auth"
import { permissionCodes } from "@/lib/constants"
import { formatDateTime } from "@/lib/format"
import { useDebouncedValue } from "@/lib/use-debounced-value"
import type { NoteItemVO } from "@/types/note"

export function NotesPage() {
  const { hasPermission } = useAuth()
  const confirm = useConfirm()
  const queryClient = useQueryClient()
  const [searchParams, setSearchParams] = useSearchParams()
  const [keyword, setKeyword] = useState(() => searchParams.get("q") ?? "")
  useEffect(() => {
    const q = searchParams.get("q")
    if (q !== null) setKeyword(q)
  }, [searchParams])
  const debouncedKeyword = useDebouncedValue(keyword, 350)
  const [pinned, setPinned] = useState("all")
  const [dateRange, setDateRange] = useState<DateRangeValue>(() => createPresetDateRange("month"))
  const [page, setPage] = useState(1)
  const [size, setSize] = useState(12)
  const [dialogOpen, setDialogOpen] = useState(false)
  const [editing, setEditing] = useState<NoteItemVO | null>(null)
  const [title, setTitle] = useState("")
  const [content, setContent] = useState("")
  const [pinnedValue, setPinnedValue] = useState(false)
  const [tab, setTab] = useState("split")
  const [submitting, setSubmitting] = useState(false)

  const canAdd = hasPermission(permissionCodes.noteAdd)
  const canEdit = hasPermission(permissionCodes.noteEdit)
  const canDelete = hasPermission(permissionCodes.noteDelete)

  useEffect(() => {
    if (!dialogOpen) return
    const onKeyDown = (event: KeyboardEvent) => {
      if ((event.metaKey || event.ctrlKey) && event.key.toLowerCase() === "s") {
        event.preventDefault()
        if (!submitting) void handleSubmit()
      }
    }
    window.addEventListener("keydown", onKeyDown)
    return () => window.removeEventListener("keydown", onKeyDown)
  })

  useEffect(() => {
    if (searchParams.get("new") === "1" && canAdd) {
      openCreate()
      setSearchParams({}, { replace: true })
    }
  }, [searchParams, setSearchParams, canAdd])

  const notesQuery = useQuery({
    queryKey: ["notes", page, size, debouncedKeyword, pinned, dateRange.from, dateRange.to],
    queryFn: () =>
      fetchNotes({
        current: page,
        size,
        keyword: debouncedKeyword || undefined,
        pinned: pinned === "all" ? undefined : pinned === "pinned",
        fromDate: dateRange.from || undefined,
        toDate: dateRange.to || undefined,
      }),
    placeholderData: (previous) => previous,
  })

  const notes = notesQuery.data?.records ?? []

  const preview = useMemo(() => {
    try {
      const html = marked.parse(content || "*暂无内容*", { async: false }) as string
      return DOMPurify.sanitize(html)
    } catch {
      return ""
    }
  }, [content])

  const refresh = () => {
    void queryClient.invalidateQueries({ queryKey: ["notes"] })
    void queryClient.invalidateQueries({ queryKey: ["overview"] })
  }

  const deleteMutation = useMutation({
    mutationFn: deleteNote,
    onSuccess: () => {
      toast.success("笔记已删除")
      refresh()
    },
  })

  const togglePinMutation = useMutation({
    mutationFn: ({ id, pinned }: { id: string; pinned: boolean }) => setNotePinned(id, pinned),
    onSuccess: (_data, { pinned }) => {
      toast.success(pinned ? "已置顶笔记" : "已取消置顶")
      refresh()
    },
  })

  function openCreate() {
    setEditing(null)
    setTitle("")
    setContent("")
    setPinnedValue(false)
    setTab(typeof window !== "undefined" && window.innerWidth >= 1024 ? "split" : "edit")
    setDialogOpen(true)
  }

  function openEdit(note: NoteItemVO) {
    setEditing(note)
    setTitle(note.title)
    setContent(note.content ?? "")
    setPinnedValue(note.pinned)
    setTab(typeof window !== "undefined" && window.innerWidth >= 1024 ? "split" : "edit")
    setDialogOpen(true)
  }

  const handleSubmit = async () => {
    if (!title.trim()) {
      toast.error("请输入笔记标题")
      return
    }
    setSubmitting(true)
    try {
      if (editing) {
        await updateNote(editing.id, { title: title.trim(), content, pinned: pinnedValue })
        toast.success("笔记已保存")
      } else {
        await createNote({ title: title.trim(), content, pinned: pinnedValue })
        toast.success("笔记已创建")
      }
      setDialogOpen(false)
      refresh()
    } catch {
      // http 已提示，保留弹窗让用户重试
    } finally {
      setSubmitting(false)
    }
  }

  const handleDelete = async (note: NoteItemVO) => {
    const ok = await confirm({
      title: `删除笔记「${note.title}」？`,
      description: "笔记会移入回收站，可在回收站恢复。",
      confirmText: "删除笔记",
    })
    if (ok) deleteMutation.mutate(note.id)
  }

  return (
    <div className="grid gap-5">
      <PageHeader
        title="记事本"
        actions={
          canAdd ? (
            <Button size="sm" onClick={openCreate}>
              <Plus /> 新建笔记
            </Button>
          ) : undefined
        }
      />

      {notesQuery.isError && (
        <QueryErrorState
          compact
          title="笔记列表加载失败"
          onRetry={() => void notesQuery.refetch()}
        />
      )}

      <div className="flex flex-wrap items-center gap-2">
        <SearchInput
          value={keyword}
          onChange={(value) => {
            setKeyword(value)
            setPage(1)
          }}
          placeholder="搜索标题或正文…"
          className="w-full sm:w-[300px]"
        />
        <Select
          value={pinned}
          onValueChange={(value) => {
            setPinned(value)
            setPage(1)
          }}
        >
          <SelectTrigger className="w-[130px]">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="all">全部笔记</SelectItem>
            <SelectItem value="pinned">仅置顶</SelectItem>
            <SelectItem value="normal">仅未置顶</SelectItem>
          </SelectContent>
        </Select>
        <DateRangePicker
          value={dateRange}
          onChange={(next) => {
            setDateRange(next)
            setPage(1)
          }}
        />
        <div className="ml-auto text-[11px] text-muted-foreground">
          共 {notesQuery.data?.total ?? 0} 篇
        </div>
      </div>

      {notesQuery.isLoading ? (
        <NoteCardSkeleton count={6} />
      ) : notesQuery.isError && !notesQuery.data ? (
        <Card>
          <QueryErrorState
            title="笔记列表加载失败"
            description="暂时无法读取笔记记录，请稍后重试。"
            onRetry={() => void notesQuery.refetch()}
          />
        </Card>
      ) : notes.length === 0 ? (
        <Card>
          <EmptyState
            icon={NotebookPen}
            title={debouncedKeyword ? "没有匹配的笔记" : "还没有笔记"}
            description={debouncedKeyword ? "换个关键词试试。" : "新建一篇 Markdown 笔记，把需要记住的事写下来。"}
            action={
              canAdd ? (
                <Button size="sm" onClick={openCreate}>
                  <Plus /> 新建笔记
                </Button>
              ) : undefined
            }
          />
        </Card>
      ) : (
        <div className="grid gap-3 sm:grid-cols-2 xl:grid-cols-3 animate-content-enter">
          {notes.map((note) => (
            <Card
              key={note.id}
              className="group cursor-pointer gap-0 py-0 transition-[border-color,box-shadow,transform] duration-200 hover:-translate-y-0.5 hover:border-primary/25 hover:shadow-[0_8px_30px_rgba(15,23,42,0.05)]"
              onClick={() => (canEdit ? openEdit(note) : undefined)}
            >
              <div className="flex items-start justify-between gap-2 p-4 pb-3">
                <div className="flex min-w-0 items-center gap-2">
                  {note.pinned && <Pin className="size-3.5 shrink-0 fill-primary text-primary" />}
                  <div className="truncate text-[14px] font-semibold">{note.title}</div>
                </div>
                <div className="flex shrink-0 items-center gap-0.5">
                  {canEdit && (
                    <Button
                      variant="ghost"
                      size="icon-sm"
                      className={note.pinned ? "text-primary" : "opacity-0 group-hover:opacity-100"}
                      aria-label={note.pinned ? "取消置顶" : "置顶笔记"}
                      onClick={(event) => {
                        event.stopPropagation()
                        togglePinMutation.mutate({ id: note.id, pinned: !note.pinned })
                      }}
                    >
                      <Pin className={note.pinned ? "size-3.5 fill-primary" : "size-3.5"} />
                    </Button>
                  )}
                  <DropdownMenu>
                    <DropdownMenuTrigger asChild>
                      <Button
                        variant="ghost"
                        size="icon-sm"
                        className="shrink-0 opacity-60 group-hover:opacity-100"
                        onClick={(event) => event.stopPropagation()}
                      >
                        <MoreHorizontal />
                      </Button>
                    </DropdownMenuTrigger>
                  <DropdownMenuContent align="end" onClick={(event) => event.stopPropagation()}>
                    <DropdownMenuItem onSelect={() => openEdit(note)}>
                      <Eye /> 查看 / 编辑
                    </DropdownMenuItem>
                    {canEdit && (
                      <DropdownMenuItem onSelect={() => openEdit(note)}>
                        <Pencil /> 编辑
                      </DropdownMenuItem>
                    )}
                    {canDelete && (
                      <>
                        <DropdownMenuSeparator />
                        <DropdownMenuItem variant="destructive" onSelect={() => void handleDelete(note)}>
                          <Trash2 /> 删除
                        </DropdownMenuItem>
                      </>
                    )}
                  </DropdownMenuContent>
                  </DropdownMenu>
                </div>
              </div>
              <div className="line-clamp-5 whitespace-pre-wrap px-4 text-[12px] leading-relaxed text-muted-foreground">
                {note.content || "（空白笔记）"}
              </div>
              <div className="mt-auto flex items-center justify-between gap-2 border-t border-border/70 px-4 py-2.5 text-[10px] text-muted-foreground">
                <span>{formatDateTime(note.updateTime)}</span>
                {note.pinned ? <Badge variant="default">置顶</Badge> : <span>#{note.id.slice(-6)}</span>}
              </div>
            </Card>
          ))}
        </div>
      )}

      {notesQuery.data && notesQuery.data.total > 0 && (
        <div className="rounded-xl border border-border bg-card">
          <TablePagination
            total={notesQuery.data.total}
            current={notesQuery.data.current}
            size={notesQuery.data.size}
            pages={notesQuery.data.pages}
            onPageChange={setPage}
            onSizeChange={(next) => {
              setSize(next)
              setPage(1)
            }}
          />
        </div>
      )}

      <Dialog open={dialogOpen} onOpenChange={setDialogOpen}>
        <DialogContent
          className={
            tab === "split"
              ? "max-h-[calc(100dvh-2rem)] overflow-y-auto sm:max-w-5xl"
              : "max-h-[calc(100dvh-2rem)] overflow-y-auto sm:max-w-3xl"
          }
        >
          <DialogHeader>
            <DialogTitle className="flex items-center justify-between pr-6">
              <span>{editing ? "编辑笔记" : "新建笔记"}</span>
              <span className="text-[11px] font-normal text-muted-foreground">Ctrl/⌘ + S 保存</span>
            </DialogTitle>
          </DialogHeader>
          <div className="grid gap-4">
            <Input
              value={title}
              onChange={(event) => setTitle(event.target.value)}
              placeholder="笔记标题"
              className="h-10 text-[14px] font-medium"
            />
            <Tabs value={tab} onValueChange={setTab}>
              <div className="flex items-center justify-between">
                <TabsList>
                  <TabsTrigger value="split" className="hidden lg:inline-flex">
                    <Columns2 className="size-3.5" /> 分屏
                  </TabsTrigger>
                  <TabsTrigger value="edit">编辑</TabsTrigger>
                  <TabsTrigger value="preview">预览</TabsTrigger>
                </TabsList>
                <div className="flex items-center gap-2 text-[12px] text-muted-foreground">
                  <Pin className="size-3.5" />
                  置顶
                  <Switch checked={pinnedValue} onCheckedChange={setPinnedValue} />
                </div>
              </div>
              <TabsContent value="split" className="grid gap-3 lg:grid-cols-2">
                <Textarea
                  value={content}
                  onChange={(event) => setContent(event.target.value)}
                  placeholder="# 标题&#10;&#10;支持 Markdown：**粗体**、- 列表、`代码`、[链接](https://example.com)"
                  className="min-h-[400px] font-mono text-[12px] leading-6"
                />
                <div
                  className="markdown-body max-h-[400px] min-h-[400px] overflow-y-auto rounded-lg border border-border bg-card p-5 scrollbar-thin"
                  dangerouslySetInnerHTML={{ __html: preview }}
                />
              </TabsContent>
              <TabsContent value="edit">
                <Textarea
                  value={content}
                  onChange={(event) => setContent(event.target.value)}
                  placeholder="# 标题&#10;&#10;支持 Markdown：**粗体**、- 列表、`代码`、[链接](https://example.com)"
                  className="min-h-[360px] font-mono text-[12px] leading-6"
                />
              </TabsContent>
              <TabsContent value="preview">
                <div
                  className="markdown-body min-h-[360px] rounded-lg border border-border bg-card p-5"
                  dangerouslySetInnerHTML={{ __html: preview }}
                />
              </TabsContent>
            </Tabs>
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setDialogOpen(false)}>
              取消
            </Button>
            <Button onClick={() => void handleSubmit()} disabled={submitting}>
              {submitting ? "保存中…" : "保存笔记"}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  )
}

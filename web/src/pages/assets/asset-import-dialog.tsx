import { ImportDialog } from "@/components/shared/import-dialog"

/** 资产导入：复用通用导入弹窗，只保留资产特有的文案与接口。 */
export function AssetImportDialog({
  open,
  onOpenChange,
  onImported,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  onImported: () => void
}) {
  return (
    <ImportDialog
      open={open}
      onOpenChange={onOpenChange}
      title="批量导入资产"
      description="支持 .xlsx 或 .csv 文件（最大 10MB，最多 5000 行）。分类与位置按名称精确匹配现有条目。"
      templateUrl="/asset/items/import/template"
      importUrl="/asset/items/import"
      templatePrefix="asset-import-template"
      successLabel="资产"
      onImported={onImported}
    />
  )
}

export function flattenTree<T extends { children: T[] }>(
  nodes: T[],
  depth = 0,
): Array<{ node: T; depth: number }> {
  const out: Array<{ node: T; depth: number }> = []
  for (const node of nodes) {
    out.push({ node, depth })
    if (node.children?.length) {
      out.push(...flattenTree(node.children, depth + 1))
    }
  }
  return out
}

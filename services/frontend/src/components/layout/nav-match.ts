import { navGroups, type NavGroup, type NavItem } from "@/components/layout/nav-items";

/** Item e grupo do menu da página atual. Por segmento: "/dns-queries" não casa com "/dns". */
export function matchNav(pathname: string): { item: NavItem; group: NavGroup } | undefined {
  for (const group of navGroups) {
    const item = group.items.find((entry) => pathname === entry.to || pathname.startsWith(`${entry.to}/`));
    if (item) return { item, group };
  }
  return undefined;
}

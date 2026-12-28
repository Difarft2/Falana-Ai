import { LayoutGridIcon } from '@/icons/layout'
import type { NavItem } from './types'

export const navItems: NavItem[] = [
  {
    icon: LayoutGridIcon,
    name: 'Overview',
    path: '/',
  },
]

// Reserved for future FALA navigation groups. Keep empty until real routes exist.
export const othersItems: NavItem[] = []

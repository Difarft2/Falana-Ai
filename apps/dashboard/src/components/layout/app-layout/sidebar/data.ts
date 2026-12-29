import {
  AiIcon,
  ChatIcon,
  GearIcon,
  LayoutGridIcon,
  ListIcon,
  PluginIcon,
  TaskIcon,
  UserCircleIcon,
} from '@/icons/layout'
import type { NavItem } from './types'

export const navItems: NavItem[] = [
  {
    icon: LayoutGridIcon,
    name: 'Overview',
    path: '/',
  },
  {
    icon: ChatIcon,
    name: 'Percakapan',
    path: '/conversations',
  },
  {
    icon: AiIcon,
    name: 'Memori',
    path: '/memories',
  },
  {
    icon: UserCircleIcon,
    name: 'Kepribadian',
    path: '/personality',
  },
  {
    icon: ListIcon,
    name: 'Perilaku',
    path: '/behavior',
  },
  {
    icon: PluginIcon,
    name: 'Provider AI',
    path: '/providers',
  },
  {
    icon: TaskIcon,
    name: 'Tugas',
    path: '/tasks',
  },
  {
    icon: GearIcon,
    name: 'Sistem',
    path: '/system',
  },
]

export const othersItems: NavItem[] = []

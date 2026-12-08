import styles from './typeahead-scroll-menu.module.css'
import type { BaseTypeaheadMenu } from '@astryxdesign/core/Typeahead'

export const typeaheadScrollMenu: BaseTypeaheadMenu = {
  role: 'listbox',
  render: ({ listbox }) => <div className={styles.menu}>{listbox}</div>,
}

<script setup lang="ts">
import Button from '@oxeu/center-common/ui/Button.vue'
import Icon from '@oxeu/center-common/ui/Icon.vue'
import { navigateDocument } from '@oxeu/center-common/ui/navigation.ts'
import NavigationLink from '@oxeu/center-common/ui/NavigationLink.vue'
import DropdownMenu from '@oxeu/center-common/ui/DropdownMenu.vue'
import WorkspaceShell from '@oxeu/center-common/ui/WorkspaceShell.vue'
import DangerActions from './DangerActions.vue'
import { computed, defineAsyncComponent, nextTick, ref, watch } from 'vue'
import { api } from './core.ts'
import { createPage } from './page.ts'
import { createForm } from './forms.ts'
import { dangerAction } from './danger.ts'
import type { PageData } from './data.ts'
import type { Copy } from './i18n.ts'
import type { Theme } from './theme.ts'

const DialogPanel = defineAsyncComponent(() => import('./DialogPanel.vue'))

const { data, msg, theme, mode } = defineProps<{
  data: PageData
  msg: Copy['msg']
  theme: Theme
  mode: 'workspace' | 'docs' | 'auth'
}>()

const emit = defineEmits<{ toggleTheme: [] }>()
const brandIcon = {
  src: '/static/brand/icon-32.webp',
  srcset: '/static/brand/icon-64.webp 2x, /static/brand/icon-128.webp 4x',
}
const themeLabel = computed(() => msg(theme === 'dark' ? 'theme.toLight' : 'theme.toDark'))
const themeIcon = computed(() => (theme === 'dark' ? 'moon-line' : 'sun-line'))
const docPage = computed(() => data.docPage ?? 'index')
const rawDocument = computed(() => `/docs/${docPage.value}.md`)
const docsLinks = [
  { page: 'index', href: '/docs/', label: 'docs.overview', icon: 'book-open-line' },
  { page: 'api', href: '/docs/api', label: 'docs.api', icon: 'code-s-slash-line' },
  { page: 'sdk', href: '/docs/sdk', label: 'docs.sdk', icon: 'terminal-box-line' },
  { page: 'mcp', href: '/docs/mcp', label: 'docs.mcp', icon: 'plug-line' },
]
const secondaryLinks = computed(() =>
  docsLinks.map((link) => ({
    href: link.href,
    label: msg(link.label),
    icon: link.icon,
    current: docPage.value === link.page,
  })),
)
const links = computed(() => {
  const nav = []
  if (data.loggedIn) {
    nav.push({
      href: '/projects',
      label: msg('nav.projects'),
      icon: 'folder-line',
      current: data.page === 'projects' || data.page === 'project',
    })
  }
  if (data.isAdmin) {
    nav.push({
      href: '/settings',
      label: msg('title.settings'),
      icon: 'settings-3-line',
      current: data.page === 'settings',
    })
  }
  return nav.concat({
    href: '/docs/',
    label: msg('nav.docs'),
    icon: 'book-open-line',
    current: mode === 'docs',
  })
})

const avatarFailed = ref(false)
const avatarSource = computed(() => data.me?.avatar_url ?? '')
const showAvatar = computed(() => Boolean(avatarSource.value) && !avatarFailed.value)
watch(avatarSource, () => {
  avatarFailed.value = false
})
const accountName = computed(() => data.me?.name.trim() || data.me?.email || '')
const avatarInitial = computed(() => Array.from(accountName.value)[0]?.toLocaleUpperCase() ?? '')
const identityLabel = computed(() => `${accountName.value} ${roleLabel.value}`.trim())
const roleLabel = computed(() => (data.me === null ? '' : msg(`role.${data.me.role}`)))
const form = createForm(createPage(data))
const userMenu = ref<InstanceType<typeof DropdownMenu> | null>(null)
const accountActions = computed(() => [
  dangerAction(form, 'signOut', msg('nav.signOut'), accountName.value, logout),
])
watch(
  () => form.open,
  async (open) => {
    if (!open) {
      await nextTick()
      userMenu.value?.focus()
    }
  },
)
async function logout(): Promise<void> {
  await api('/logout', { method: 'POST', csrf: data.csrf })
  navigateDocument('/login', 'sign-out')
}
</script>

<template>
  <NavigationLink class="skip-link" href="#main">{{ msg('nav.skip') }}</NavigationLink>
  <WorkspaceShell
    :mode="mode"
    :links="links"
    :nav-label="msg('nav.main')"
    :secondary-links="secondaryLinks"
    :secondary-nav-label="msg('docs.navigation')"
    :secondary-title="msg('nav.docs')"
    sidebar-storage-key="cc_sidebar_collapsed"
    :collapse-label="msg('nav.collapseSidebar')"
    :expand-label="msg('nav.expandSidebar')"
  >
    <template #brand>
      <NavigationLink class="workspace-brand-link" href="/projects">
        <img
          class="brand-image"
          :src="brandIcon.src"
          :srcset="brandIcon.srcset"
          width="32"
          height="32"
          alt=""
        />
        <span>{{ msg('app.name') }}</span>
      </NavigationLink>
    </template>
    <template v-if="mode === 'docs'" #secondary-footer>
      <Button :href="rawDocument" variant="ghost" size="sm" block align="start">
        {{ msg('docs.raw') }}
      </Button>
    </template>
    <template #utilities>
      <Button
        :aria-label="themeLabel"
        @click="emit('toggleTheme')"
        variant="ghost"
        content="icon"
        :icon="themeIcon"
      />
      <DropdownMenu :label="data.languageLabel" compact>
        <template #trigger><Icon name="global-line" /></template>
        <Button
          v-for="language in data.languages"
          :key="language.tag"
          :href="`/language?lang=${language.tag}`"
          :aria-current="language.tag === data.lang ? 'true' : undefined"
          variant="ghost"
          block
          align="start"
          >{{ language.label }}</Button
        >
      </DropdownMenu>
    </template>
    <template v-if="data.loggedIn && data.me" #account>
      <DropdownMenu ref="userMenu" :label="identityLabel" block :trigger-label="accountName">
        <template #trigger>
          <div class="user-avatar" role="img" :aria-label="identityLabel">
            <img
              v-if="showAvatar"
              :src="avatarSource"
              class="avatar-image"
              alt=""
              referrerpolicy="no-referrer"
              @error="avatarFailed = true"
            />
            <span v-else-if="avatarInitial" aria-hidden="true">{{ avatarInitial }}</span>
            <Icon v-else name="user-line" />
          </div>
        </template>
        <div class="account-menu">
          <div class="account-summary">
            <div class="user-avatar account-avatar" role="img" :aria-label="identityLabel">
              <img
                v-if="showAvatar"
                :src="avatarSource"
                class="avatar-image"
                alt=""
                referrerpolicy="no-referrer"
                @error="avatarFailed = true"
              />
              <span v-else-if="avatarInitial" aria-hidden="true">{{ avatarInitial }}</span>
              <Icon v-else name="user-line" />
            </div>
            <div class="account-identity">
              <p class="account-name">{{ accountName }}</p>
              <p class="account-role">{{ roleLabel }}</p>
            </div>
          </div>
          <div class="account-links">
            <Button
              href="/keys"
              :aria-current="data.page === 'keys' ? 'page' : undefined"
              :aria-label="msg('title.keys')"
              variant="ghost"
              block
              align="start"
              content="icon-text"
              icon="key-2-line"
            >
              <span>{{ msg('nav.keys') }}</span>
            </Button>
            <Button
              v-if="data.isAdmin"
              href="/users"
              :aria-current="data.page === 'users' ? 'page' : undefined"
              variant="ghost"
              block
              align="start"
              content="icon-text"
              icon="group-line"
            >
              <span>{{ msg('nav.users') }}</span>
            </Button>
          </div>
          <div class="account-actions">
            <DangerActions
              :actions="accountActions"
              :label="msg('common.more')"
              :disabled="form.busy"
            />
          </div>
        </div>
      </DropdownMenu>
    </template>
    <slot />
  </WorkspaceShell>
  <DialogPanel v-if="form.open" :form="form" :msg="msg" />
</template>

<style lang="less" scoped>
.brand-image {
  width: 2rem;
  height: 2rem;
  flex-shrink: 0;
  border-radius: var(--radius-md);
}

.account-menu {
  width: 14rem;
  max-width: 100%;
}

.account-summary {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  padding: 0.5rem;
}

.account-avatar {
  width: 2.5rem;
  height: 2.5rem;
}

.account-identity {
  min-width: 0;
  overflow-wrap: break-word;
}

.account-name {
  font-weight: 600;
}

.account-role {
  color: var(--color-muted-foreground);
  font-size: 0.75rem;
  line-height: 1rem;
}

.account-links,
.account-actions {
  border-block-start: 1px solid var(--color-divider);
  padding-block-start: 0.25rem;
}

.account-actions {
  margin-block-start: 0.25rem;
}
</style>

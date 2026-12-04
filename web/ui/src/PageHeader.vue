<script setup lang="ts">
import Button from '@oxeu/center-common/ui/Button.vue'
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
const themeIcon = computed(() => (theme === 'dark' ? 'ri-moon-line' : 'ri-sun-line'))
const navLabel = computed(() => msg(mode === 'docs' ? 'docs.navigation' : 'nav.main'))
const docPage = computed(() => data.docPage ?? 'index')
const rawDocument = computed(() => `/docs/${docPage.value}.md`)
const docsLinks = [
  { page: 'index', href: '/docs/', label: 'docs.overview', icon: 'ri-book-open-line' },
  { page: 'api', href: '/docs/api', label: 'docs.api', icon: 'ri-code-s-slash-line' },
  { page: 'sdk', href: '/docs/sdk', label: 'docs.sdk', icon: 'ri-terminal-box-line' },
  { page: 'mcp', href: '/docs/mcp', label: 'docs.mcp', icon: 'ri-plug-line' },
]
const links = computed(() => {
  const nav = []
  if (data.loggedIn) {
    nav.push({
      href: '/projects',
      label: msg('nav.projects'),
      icon: 'ri-folder-line',
      current: data.page === 'projects' || data.page === 'project',
    })
  }
  if (data.isAdmin) {
    nav.push({
      href: '/settings',
      label: msg('title.settings'),
      icon: 'ri-settings-3-line',
      current: data.page === 'settings',
    })
  }
  if (mode === 'docs') {
    return nav.concat(
      docsLinks.map((link) => ({
        href: link.href,
        label: msg(link.label),
        icon: link.icon,
        current: docPage.value === link.page,
      })),
    )
  }
  return nav.concat({
    href: '/docs/',
    label: msg('nav.docs'),
    icon: 'ri-book-open-line',
    current: false,
  })
})

const avatarFailed = ref(false)
const avatarSource = computed(() => data.me?.avatar_url ?? '')
const showAvatar = computed(() => Boolean(avatarSource.value) && !avatarFailed.value)
watch(avatarSource, () => {
  avatarFailed.value = false
})
const roleIcon = computed(() => {
  if (data.me?.role === 'admin') return 'ri-vip-crown-line'
  return 'ri-eye-line'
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
  <NavigationLink
    class="sr-only focus:not-sr-only focus:fixed focus:top-2 focus:left-2 focus:z-50"
    href="#main"
  >
    <span class="block rounded-md bg-card px-2 py-1">{{ msg('nav.skip') }}</span>
  </NavigationLink>
  <WorkspaceShell
    :mode="mode"
    :links="links"
    :nav-label="navLabel"
    sidebar-storage-key="cc_sidebar_collapsed"
    :collapse-label="msg('nav.collapseSidebar')"
    :expand-label="msg('nav.expandSidebar')"
  >
    <template #brand>
      <NavigationLink class="workspace-brand-link" href="/projects">
        <img
          class="size-8 shrink-0 rounded-md"
          :src="brandIcon.src"
          :srcset="brandIcon.srcset"
          width="32"
          height="32"
          alt=""
        />
        <span>{{ msg('app.name') }}</span>
      </NavigationLink>
    </template>
    <template #utilities>
      <Button v-if="mode === 'docs'" :href="rawDocument" variant="ghost" size="sm">
        {{ msg('docs.raw') }}
      </Button>
      <Button
        :aria-label="themeLabel"
        @click="emit('toggleTheme')"
        variant="ghost"
        content="icon"
        :icon="themeIcon"
      />
      <DropdownMenu :label="data.languageLabel" compact>
        <template #trigger><i class="ri-global-line" aria-hidden="true"></i></template>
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
      <DropdownMenu ref="userMenu" :label="identityLabel" compact>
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
            <i v-else class="ri-user-line" aria-hidden="true"></i>
          </div>
        </template>
        <div class="w-56 max-w-full">
          <div class="flex items-center gap-2 p-2">
            <div class="user-avatar h-10 w-10" role="img" :aria-label="identityLabel">
              <img
                v-if="showAvatar"
                :src="avatarSource"
                class="avatar-image"
                alt=""
                referrerpolicy="no-referrer"
                @error="avatarFailed = true"
              />
              <span v-else-if="avatarInitial" aria-hidden="true">{{ avatarInitial }}</span>
              <i v-else class="ri-user-line" aria-hidden="true"></i>
            </div>
            <div class="min-w-0">
              <p class="break-words text-sm font-semibold">{{ accountName }}</p>
              <div class="flex items-center gap-1.5">
                <span class="badge role-badge" :data-role="data.me.role" aria-hidden="true">
                  <i :class="roleIcon" aria-hidden="true"></i>
                </span>
                <p class="text-xs text-muted-foreground">{{ roleLabel }}</p>
              </div>
            </div>
          </div>
          <div class="border-t border-divider pt-1">
            <Button
              href="/keys"
              :aria-current="data.page === 'keys' ? 'page' : undefined"
              :aria-label="msg('title.keys')"
              variant="ghost"
              block
              align="start"
              content="icon-text"
              icon="ri-key-2-line"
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
              icon="ri-group-line"
            >
              <span>{{ msg('nav.users') }}</span>
            </Button>
          </div>
          <div class="mt-1 border-t border-divider pt-1">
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

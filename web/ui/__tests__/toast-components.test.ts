import ToastViewport from '@oxeu/center-common/ui/ToastViewport.vue'
import { mount } from '@vue/test-utils'
import { expect, it, vi } from 'vite-plus/test'
import { h, nextTick } from 'vue'
import DialogPanel from '../src/DialogPanel.vue'
import { createForm } from '../src/forms.ts'
import { createCopy } from '../src/i18n.ts'
import { mountToasts, notify, setToastTheme } from '../src/toast.ts'

const viewport = () => document.body.querySelector<HTMLElement>('.ui-toast-host')!

it('localizes the viewport and keeps notifications visible in a native drawer', async () => {
  HTMLDialogElement.prototype.showModal = function () {
    this.open = true
  }
  HTMLDialogElement.prototype.close = function () {
    this.open = false
  }
  const { msg } = createCopy('zh-CN')
  const form = createForm({ msg, csrf: '', describe: String, report: vi.fn() })
  mountToasts('zh-CN', '', 'light')
  const wrapper = mount(
    { render: () => [h(ToastViewport), h(DialogPanel, { form, msg })] },
    { attachTo: document.body },
  )
  try {
    expect(viewport().getAttribute('aria-label')).toBe('通知')
    expect(viewport().getAttribute('data-toast-theme')).toBe('light')
    setToastTheme('dark')
    form.show('Edit project', [{ key: 'name', label: 'common.name' }], {}, async () => {})
    await nextTick()
    notify('error', '保存失败')
    await nextTick()

    const drawer = wrapper.get<HTMLDialogElement>('dialog.drawer-panel')
    expect(drawer.element.open).toBe(true)
    expect(drawer.get('.ui-toast-title').text()).toBe('保存失败')
    expect(drawer.get('[data-toast-dismiss]').attributes('aria-label')).toBe('关闭通知')

    form.busy = true
    await nextTick()
    await drawer.trigger('cancel')
    expect(form.open).toBe(true)
    expect(drawer.get('.drawer-footer button[type="button"]').attributes('disabled')).toBeDefined()

    form.busy = false
    await nextTick()
    await drawer.trigger('cancel')
    await nextTick()
    expect(drawer.element.open).toBe(false)
    expect(viewport().parentElement).toBe(document.body)
    expect(viewport().getAttribute('data-toast-theme')).toBe('dark')
    expect(viewport().querySelector('[role="alert"]')?.textContent).toBe('保存失败')
  } finally {
    viewport().querySelector<HTMLButtonElement>('[data-toast-dismiss]')?.click()
    wrapper.unmount()
  }
})

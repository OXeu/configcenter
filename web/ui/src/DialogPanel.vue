<script setup lang="ts">
import Button from '@oxeu/center-common/ui/Button.vue'
import { computed, useId } from 'vue'
import DropdownSelect from '@oxeu/center-common/ui/DropdownSelect.vue'
import CheckboxField from '@oxeu/center-common/ui/CheckboxField.vue'
import ModalDialog from '@oxeu/center-common/ui/ModalDialog.vue'
import SideDrawer from '@oxeu/center-common/ui/SideDrawer.vue'
import ConfigValueEditor from './ConfigValueEditor.vue'
import type { createForm } from './forms.ts'
import type { Copy } from './i18n.ts'

const formId = useId()
const { form, msg } = defineProps<{ form: ReturnType<typeof createForm>; msg: Copy['msg'] }>()
const isDrawer = computed(
  () => !form.token && (form.fields.length > 0 || form.scopes !== null || form.secret !== null),
)
const drawerSize = computed(() =>
  form.fields.some((field) => field.multiline && !field.options) ? 'wide' : 'normal',
)
const submitVariant = computed(() => (form.danger ? 'danger' : 'primary'))
const submitDisabled = computed(() => form.busy || form.revealing)
const validationError = computed(() => form.error)
const canAddScope = computed(() =>
  form.scopeProjects.some(
    (option) => !form.scopes?.some((scope) => scope.project === option.value),
  ),
)
function close() {
  if (!form.busy) form.open = false
}
function hidden(field: { sensitive?: boolean }) {
  return sensitive(field) && !form.valueRevealed
}
function sensitive(field: { sensitive?: boolean }) {
  return field.sensitive && (form.secret || form.keepSecret)
}
function setValue(key: string, value: string) {
  form.values[key] = value
  form.touch(key)
}
</script>
<template>
  <SideDrawer
    v-if="isDrawer"
    :open="form.open"
    :title="form.title"
    :subtitle="form.description"
    :size="drawerSize"
    :busy="form.busy"
    :close-label="msg('common.close')"
    :expand-label="msg('dialog.fullWidth')"
    @close="close"
  >
    <form :id="formId" class="space-y-4 pb-4" @submit.prevent="form.submit">
      <CheckboxField
        v-if="form.secret !== null"
        v-model="form.secret"
        :label="msg('dialog.itemSecret')"
        :disabled="form.busy"
      />
      <div v-for="field in form.fields" :key="field.key" class="field">
        <span v-if="hidden(field)">{{ msg(field.label) }}</span>
        <label v-else :for="`${formId}-${field.key}`">{{ msg(field.label) }}</label>
        <span v-if="hidden(field)">{{ form.secretMask || msg('secret.mask') }}</span>
        <DropdownSelect
          v-else-if="field.options"
          :id="`${formId}-${field.key}`"
          v-model="form.values[field.key]"
          :label="msg(field.label)"
          :options="field.options"
          :required="field.required"
          :disabled="form.busy"
        />
        <ConfigValueEditor
          v-else-if="field.multiline"
          v-slot="{ syncScroll, setComposing }"
          :value="form.values[field.key] ?? ''"
          :msg="msg"
          :disabled="form.busy"
          @format="setValue(field.key, $event)"
        >
          <textarea
            :id="`${formId}-${field.key}`"
            v-model="form.values[field.key]"
            class="input config-value-input"
            wrap="off"
            spellcheck="false"
            autocapitalize="off"
            :required="field.required"
            :disabled="form.busy"
            @input="form.touch(field.key)"
            @scroll="syncScroll"
            @compositionstart="setComposing(true)"
            @compositionend="setComposing(false)"
          ></textarea>
        </ConfigValueEditor>
        <input
          v-else
          :id="`${formId}-${field.key}`"
          v-model="form.values[field.key]"
          class="input"
          :required="field.required"
          :disabled="form.busy"
        />
        <Button
          v-if="sensitive(field)"
          type="button"
          :disabled="form.busy || form.revealing"
          :aria-pressed="form.valueRevealed"
          @click="form.toggleValue()"
          variant="ghost"
        >
          {{ msg(form.valueRevealed ? 'secret.hide' : 'secret.show') }}
        </Button>
        <Button
          v-if="field.sensitive && form.keepSecret"
          type="button"
          :disabled="form.busy || form.revealing"
          @click="form.replaceValue()"
          variant="secondary"
        >
          {{ msg('secret.replace') }}
        </Button>
      </div>
      <section v-if="form.scopes !== null" class="space-y-3">
        <h3 class="text-sm font-medium">{{ msg('keys.scopes') }}</h3>
        <p class="field">{{ msg('keys.scopeHelp') }}</p>
        <fieldset
          v-for="scope in form.scopes"
          :key="scope.id"
          class="card space-y-3 bg-muted"
          :aria-label="msg('keys.scopeProject')"
        >
          <div class="flex items-center gap-2">
            <DropdownSelect
              :id="`${formId}-scope-${scope.id}`"
              v-model="scope.project"
              @update:model-value="form.limitScope(scope)"
              class="min-w-0 flex-1"
              :label="msg('keys.scopeProject')"
              :options="form.scopeProjects"
              :disabled="form.busy"
              required
            />
            <Button
              type="button"
              :aria-label="msg('keys.excludeScope')"
              :disabled="form.busy"
              @click="form.excludeScope(scope.id)"
              variant="secondary"
              content="icon"
              icon="ri-close-line"
            >
            </Button>
          </div>
          <div class="grid gap-1 sm:grid-cols-2">
            <CheckboxField
              v-for="permission in form.permissionsFor(scope)"
              :key="permission.value"
              v-model="scope.permissions"
              :label="permission.label"
              :value="permission.value"
              :disabled="form.busy"
            />
          </div>
        </fieldset>
        <Button
          v-if="canAddScope"
          type="button"
          :disabled="form.busy"
          @click="form.addScope()"
          variant="secondary"
        >
          {{ msg('keys.addScope') }}
        </Button>
      </section>
      <p v-if="validationError" class="field">{{ validationError }}</p>
    </form>
    <template #footer>
      <div class="flex flex-wrap justify-end gap-2">
        <Button :disabled="form.busy" @click="close" variant="ghost">
          {{ msg('common.cancel') }}
        </Button>
        <Button :form="formId" :variant="submitVariant" type="submit" :disabled="submitDisabled">
          {{ msg('confirm.ok') }}
        </Button>
      </div>
    </template>
  </SideDrawer>
  <ModalDialog
    v-else
    :open="form.open"
    :title="form.title"
    :busy="form.busy"
    :close-label="msg('common.close')"
    @close="close"
  >
    <div v-if="form.token" class="space-y-3">
      <p class="field">
        {{ msg('projects.tokenIssued') }}
        <code class="select-all break-all rounded-md bg-muted p-2 text-foreground">
          {{ form.token }}
        </code>
      </p>
      <div class="flex justify-end">
        <Button variant="primary" :disabled="form.busy" @click="close">
          {{ msg('common.close') }}
        </Button>
      </div>
    </div>
    <form v-else class="space-y-3" @submit.prevent="form.submit">
      <p v-if="form.description" class="field">{{ form.description }}</p>
      <p v-if="validationError" class="field">{{ validationError }}</p>
      <div class="flex flex-wrap justify-end gap-2">
        <Button :disabled="form.busy" @click="close" variant="ghost">
          {{ msg('common.cancel') }}
        </Button>
        <Button :variant="submitVariant" type="submit" :disabled="submitDisabled">
          {{ msg('confirm.ok') }}
        </Button>
      </div>
    </form>
  </ModalDialog>
</template>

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
    <form :id="formId" class="editor-form" @submit.prevent="form.submit">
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
      <section v-if="form.scopes !== null" class="scope-list">
        <h3 class="scope-heading">{{ msg('keys.scopes') }}</h3>
        <p class="field">{{ msg('keys.scopeHelp') }}</p>
        <fieldset
          v-for="scope in form.scopes"
          :key="scope.id"
          class="card scope-card"
          :aria-label="msg('keys.scopeProject')"
        >
          <div class="scope-project-row">
            <DropdownSelect
              :id="`${formId}-scope-${scope.id}`"
              v-model="scope.project"
              @update:model-value="form.limitScope(scope)"
              class="scope-project-select"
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
              icon="close-line"
            >
            </Button>
          </div>
          <div class="scope-permissions">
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
      <div class="dialog-actions">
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
    <div v-if="form.token" class="issued-token">
      <p class="field">
        {{ msg('projects.tokenIssued') }}
        <code class="token-value">
          {{ form.token }}
        </code>
      </p>
      <div class="dialog-actions">
        <Button variant="primary" :disabled="form.busy" @click="close">
          {{ msg('common.close') }}
        </Button>
      </div>
    </div>
    <form v-else class="confirmation-form" @submit.prevent="form.submit">
      <p v-if="form.description" class="field">{{ form.description }}</p>
      <p v-if="validationError" class="field">{{ validationError }}</p>
      <div class="dialog-actions">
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

<style lang="less" scoped>
.editor-form > :not(:first-child) {
  margin-block-start: 1rem;
}

.editor-form {
  padding-block-end: 1rem;
}

:is(.scope-list, .scope-card, .issued-token, .confirmation-form) > :not(:first-child) {
  margin-block-start: 0.75rem;
}

.scope-heading {
  font-weight: 500;
}

.scope-card {
  min-inline-size: 0;
  background: var(--color-muted);
}

.scope-project-row {
  display: flex;
  align-items: center;
  gap: 0.5rem;
}

.scope-project-select {
  min-width: 0;
  flex: 1;
}

.scope-permissions {
  display: grid;
  gap: 0.25rem;

  @media (min-width: 640px) {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

.dialog-actions {
  display: flex;
  flex-wrap: wrap;
  justify-content: flex-end;
  gap: 0.5rem;
}

.token-value {
  user-select: all;
  word-break: break-all;
  border-radius: var(--radius-md);
  background: var(--color-muted);
  color: var(--color-foreground);
  padding: 0.5rem;
}
</style>

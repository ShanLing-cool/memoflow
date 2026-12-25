<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { ArrowUp, ArrowDown, Trash2, Pencil, FolderOpen, Download, Upload, Keyboard } from 'lucide-vue-next'
import { useMemoStore } from '@/stores/useMemoStore'
import IconSvg from '@/components/IconSvg.vue'
import { ICON_GROUPS, searchIcons, type IconGroup } from '@/data/icons'
import { COLOR_PALETTE, type Category, type StatusNode, type ThemeMode } from '@/types/memo'
import { colorVar } from '@/utils/memoHelpers'
import { captureHotkeyEvent } from '@/utils/hotkeyRecorder'

const store = useMemoStore()

// Category form + Icon Picker
const editingCatId = ref('')
const catName = ref('')
const catIcon = ref('code')
const catColor = ref('blue')
const catDefaultTodo = ref(true)
const iconGroup = ref<IconGroup>('全部')
const iconSearch = ref('')

const filteredIcons = computed(() => searchIcons(iconSearch.value, iconGroup.value))

function startEditCategory(cat: Category) {
  editingCatId.value = cat.category_id
  catName.value = cat.category_name
  catIcon.value = cat.category_icon
  catColor.value = cat.category_color
  catDefaultTodo.value = cat.default_todo_flag
}

function resetCategoryForm() {
  editingCatId.value = ''
  catName.value = ''
  catIcon.value = 'code'
  catColor.value = 'blue'
  catDefaultTodo.value = true
}

async function submitCategory() {
  if (!catName.value.trim()) {
    store.showToast('请输入分类名称', { tone: 'error' })
    return
  }
  await store.saveCategory({
    category_id: editingCatId.value,
    category_name: catName.value.trim(),
    category_icon: catIcon.value,
    category_color: catColor.value,
    default_todo_flag: catDefaultTodo.value
  })
  resetCategoryForm()
}

async function moveCategory(idx: number, delta: -1 | 1) {
  const list = [...store.data.categories]
  const target = idx + delta
  if (target < 0 || target >= list.length) return
  ;[list[idx], list[target]] = [list[target], list[idx]]
  await store.reorderCategories(list.map((c) => c.category_id))
}

// Status form
const editingStatusId = ref('')
const statusLabel = ref('')
const statusColor = ref('blue')
const statusTerminal = ref(false)

function startEditStatus(st: StatusNode) {
  editingStatusId.value = st.status_id
  statusLabel.value = st.status_label
  statusColor.value = st.status_color
  statusTerminal.value = st.terminal_flag
}

function resetStatusForm() {
  editingStatusId.value = ''
  statusLabel.value = ''
  statusColor.value = 'blue'
  statusTerminal.value = false
}

async function submitStatus() {
  if (!statusLabel.value.trim()) {
    store.showToast('请输入状态名称', { tone: 'error' })
    return
  }
  await store.saveStatus({
    status_id: editingStatusId.value,
    status_label: statusLabel.value.trim(),
    status_color: statusColor.value,
    terminal_flag: statusTerminal.value
  })
  resetStatusForm()
}

async function moveStatus(idx: number, delta: -1 | 1) {
  const list = [...store.data.statuses]
  const target = idx + delta
  if (target < 0 || target >= list.length) return
  ;[list[idx], list[target]] = [list[target], list[idx]]
  await store.reorderStatuses(list.map((s) => s.status_id))
}

// Hotkey Recorder
const hotkeyDraft = ref(store.settings.hotkey)
const hotkeyEnabled = ref(store.settings.hotkey_enabled_flag)
const recordingHotkey = ref(false)

watch(
  () => [store.settings.hotkey, store.settings.hotkey_enabled_flag],
  ([hk, en]) => {
    hotkeyDraft.value = String(hk || 'Alt+Space')
    hotkeyEnabled.value = Boolean(en)
  }
)

function handleHotkeyKeydown(ev: KeyboardEvent) {
  ev.preventDefault()
  ev.stopPropagation()
  const res = captureHotkeyEvent({
    key: ev.key,
    code: ev.code,
    ctrlKey: ev.ctrlKey,
    altKey: ev.altKey,
    shiftKey: ev.shiftKey
  })
  if (res.action === 'cancel') {
    recordingHotkey.value = false
    return
  }
  if (res.action === 'ignore') return
  if (res.action === 'error') {
    store.showToast(res.message, { tone: 'error' })
    return
  }
  hotkeyDraft.value = res.hotkey
  recordingHotkey.value = false
}

async function applyHotkey() {
  try {
    await store.updateHotkey(hotkeyDraft.value, true)
  } catch {
    hotkeyDraft.value = store.settings.hotkey
    hotkeyEnabled.value = store.settings.hotkey_enabled_flag
  }
}

async function toggleHotkeyEnabled() {
  try {
    await store.updateHotkey(hotkeyDraft.value, hotkeyEnabled.value)
  } catch {
    hotkeyDraft.value = store.settings.hotkey
    hotkeyEnabled.value = store.settings.hotkey_enabled_flag
  }
}
</script>

<template>
  <div class="space-y-4">
    <div class="grid grid-cols-1 lg:grid-cols-12 gap-4 items-start">
      <!-- Category Manager + Icon Library -->
      <div class="lg:col-span-7 bg-[var(--card)] border border-[var(--border)] rounded-xl p-4 space-y-4">
        <div>
          <h2 class="text-sm font-semibold">自定义分类管理（内置 68 个矢量图标）</h2>
          <p class="text-xs text-[var(--muted-foreground)] mt-0.5">
            支持自由增删、排序、选择图标与色标，以及是否默认创建为待办事项
          </p>
        </div>

        <div class="space-y-2">
          <div
            v-for="(cat, idx) in store.data.categories"
            :key="cat.category_id"
            class="flex items-center justify-between gap-2 p-2.5 rounded-lg bg-[var(--content)] border border-[var(--card-border)] text-xs"
          >
            <div class="flex items-center gap-2.5 min-w-0">
              <span class="w-2.5 h-2.5 rounded-full shrink-0" :style="{ backgroundColor: colorVar(cat.category_color) }"></span>
              <IconSvg :name="cat.category_icon" :size="15" />
              <span class="font-medium truncate">{{ cat.category_name }}</span>
              <span class="text-[var(--muted-foreground)] shrink-0">
                {{ cat.default_todo_flag ? '默认待办' : '默认备忘' }}
              </span>
            </div>
            <div class="flex items-center gap-1.5 shrink-0 text-[var(--muted-foreground)]">
              <button @click="moveCategory(idx, -1)" :disabled="idx === 0" class="p-1 hover:text-[var(--foreground)] disabled:opacity-30 cursor-pointer" title="上移">
                <ArrowUp :size="13" />
              </button>
              <button @click="moveCategory(idx, 1)" :disabled="idx === store.data.categories.length - 1" class="p-1 hover:text-[var(--foreground)] disabled:opacity-30 cursor-pointer" title="下移">
                <ArrowDown :size="13" />
              </button>
              <button @click="startEditCategory(cat)" class="p-1 hover:text-[var(--foreground)] cursor-pointer" title="编辑">
                <Pencil :size="13" />
              </button>
              <button @click="store.deleteCategory(cat.category_id)" class="p-1 hover:text-[var(--error)] cursor-pointer" title="删除分类">
                <Trash2 :size="13" />
              </button>
            </div>
          </div>
        </div>

        <!-- Category Editor + Icon Picker -->
        <div class="border-t border-[var(--card-border)] pt-4 space-y-3">
          <div class="flex items-center justify-between">
            <span class="text-xs font-semibold">{{ editingCatId ? '编辑分类' : '新建分类' }}</span>
            <button
              v-if="editingCatId"
              @click="resetCategoryForm"
              class="text-xs text-[var(--link)] hover:underline cursor-pointer"
            >
              取消编辑
            </button>
          </div>

          <div class="flex flex-wrap items-center gap-2">
            <div class="inline-flex items-center gap-2 px-3 py-1.5 rounded-lg bg-[var(--content)] border border-[var(--primary)] text-xs font-medium shrink-0">
              <span class="w-2.5 h-2.5 rounded-full" :style="{ backgroundColor: colorVar(catColor) }"></span>
              <IconSvg :name="catIcon" :size="14" />
              <span>{{ catName.trim() || '分类预览' }}</span>
            </div>

            <input
              v-model="catName"
              placeholder="输入分类名称，如：客户跟进、Bug排查"
              class="flex-1 min-w-[160px] bg-[var(--content)] border border-[var(--card-border)] rounded-lg px-3 py-1.5 text-xs focus:outline-none focus:border-[var(--primary)]"
            />

            <label class="inline-flex items-center gap-1.5 px-2.5 py-1.5 rounded-lg bg-[var(--content)] border border-[var(--card-border)] text-xs cursor-pointer select-none">
              <input type="checkbox" v-model="catDefaultTodo" class="accent-[var(--primary)]" />
              <span>默认待办</span>
            </label>

            <button
              @click="submitCategory"
              class="px-4 py-1.5 rounded-lg bg-[var(--primary)] text-[var(--primary-foreground)] text-xs font-medium hover:opacity-90 cursor-pointer"
            >
              {{ editingCatId ? '保存修改' : '添加分类' }}
            </button>
          </div>

          <!-- Color Swatches -->
          <div class="flex flex-wrap items-center gap-2 text-xs">
            <span class="text-[var(--muted-foreground)]">色标：</span>
            <button
              v-for="c in COLOR_PALETTE"
              :key="c.id"
              @click="catColor = c.id"
              :title="c.label"
              class="w-6 h-6 rounded-full flex items-center justify-center border-2 cursor-pointer transition"
              :class="catColor === c.id ? 'border-[var(--foreground)] scale-110' : 'border-transparent'"
            >
              <span class="w-4 h-4 rounded-full" :style="{ backgroundColor: `var(${c.varName})` }"></span>
            </button>
          </div>

          <!-- Icon Library -->
          <div class="bg-[var(--content)] border border-[var(--card-border)] rounded-xl p-3 space-y-2.5">
            <div class="flex flex-wrap items-center justify-between gap-2">
              <div class="flex flex-wrap items-center gap-1 text-xs">
                <button
                  v-for="g in ICON_GROUPS"
                  :key="g"
                  @click="iconGroup = g"
                  class="px-2.5 py-1 rounded-md cursor-pointer"
                  :class="
                    iconGroup === g
                      ? 'bg-[var(--primary)] text-[var(--primary-foreground)] font-medium'
                      : 'bg-[var(--card)] text-[var(--muted-foreground)] hover:text-[var(--foreground)]'
                  "
                >
                  {{ g }}
                </button>
              </div>
              <input
                v-model="iconSearch"
                placeholder="中文搜图标，如 代码 / 会议 / 买菜"
                class="w-52 bg-[var(--card)] border border-[var(--card-border)] rounded-md px-2.5 py-1 text-xs focus:outline-none focus:border-[var(--primary)]"
              />
            </div>

            <div class="grid grid-cols-5 sm:grid-cols-8 gap-1.5 max-h-56 overflow-y-auto pr-1">
              <button
                v-for="ic in filteredIcons"
                :key="ic.id"
                type="button"
                @click="catIcon = ic.id"
                :title="ic.keywords"
                class="flex flex-col items-center justify-center gap-1 p-2 rounded-lg border text-xs cursor-pointer transition"
                :class="
                  catIcon === ic.id
                    ? 'border-[var(--primary)] bg-[var(--accent)] text-[var(--primary)] font-semibold'
                    : 'border-[var(--card-border)] bg-[var(--card)] hover:border-[var(--primary)]'
                "
              >
                <component :is="ic.component" :size="16" />
                <span class="truncate max-w-full">{{ ic.label }}</span>
              </button>
              <div
                v-if="!filteredIcons.length"
                class="col-span-full py-6 text-center text-xs text-[var(--muted-foreground)]"
              >
                未找到匹配的图标，换个关键词试试
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Status Workflow Manager -->
      <div class="lg:col-span-5 bg-[var(--card)] border border-[var(--border)] rounded-xl p-4 space-y-4">
        <div>
          <h2 class="text-sm font-semibold">自定义状态流转节点</h2>
          <p class="text-xs text-[var(--muted-foreground)] mt-0.5">
            可调整流转顺序、增删中间态（如“待测试 / 等回复”），至少保留 1 个活跃态与 1 个终态
          </p>
        </div>

        <div class="space-y-2">
          <div
            v-for="(st, idx) in store.data.statuses"
            :key="st.status_id"
            class="flex items-center justify-between gap-2 p-2.5 rounded-lg bg-[var(--content)] border border-[var(--card-border)] text-xs"
          >
            <div class="flex items-center gap-2">
              <span class="text-[var(--muted-foreground)] font-mono">{{ idx + 1 }}.</span>
              <span
                class="px-2 py-0.5 rounded-full border font-medium"
                :style="{ color: colorVar(st.status_color), borderColor: colorVar(st.status_color) }"
              >
                {{ st.status_label }}
              </span>
              <span class="text-[var(--muted-foreground)]">
                {{ st.terminal_flag ? '终态' : '活跃' }}
              </span>
            </div>
            <div class="flex items-center gap-1 text-[var(--muted-foreground)]">
              <button @click="moveStatus(idx, -1)" :disabled="idx === 0" class="p-1 hover:text-[var(--foreground)] disabled:opacity-30 cursor-pointer">
                <ArrowUp :size="13" />
              </button>
              <button @click="moveStatus(idx, 1)" :disabled="idx === store.data.statuses.length - 1" class="p-1 hover:text-[var(--foreground)] disabled:opacity-30 cursor-pointer">
                <ArrowDown :size="13" />
              </button>
              <button @click="startEditStatus(st)" class="p-1 hover:text-[var(--foreground)] cursor-pointer">
                <Pencil :size="13" />
              </button>
              <button @click="store.deleteStatus(st.status_id)" class="p-1 hover:text-[var(--error)] cursor-pointer">
                <Trash2 :size="13" />
              </button>
            </div>
          </div>
        </div>

        <div class="border-t border-[var(--card-border)] pt-3 space-y-2.5 text-xs">
          <div class="flex items-center justify-between">
            <span class="font-semibold">{{ editingStatusId ? '编辑状态' : '新增状态' }}</span>
            <button v-if="editingStatusId" @click="resetStatusForm" class="text-[var(--link)] hover:underline cursor-pointer">
              取消编辑
            </button>
          </div>
          <div class="flex flex-wrap items-center gap-2">
            <input
              v-model="statusLabel"
              placeholder="状态名称，如：待联调"
              class="flex-1 min-w-[120px] bg-[var(--content)] border border-[var(--card-border)] rounded-lg px-2.5 py-1.5 focus:outline-none focus:border-[var(--primary)]"
            />
            <select
              v-model="statusColor"
              class="bg-[var(--content)] border border-[var(--card-border)] rounded-lg px-2 py-1.5"
            >
              <option v-for="c in COLOR_PALETTE" :key="c.id" :value="c.id">{{ c.label }}</option>
            </select>
            <label class="inline-flex items-center gap-1.5 px-2 py-1.5 rounded-lg bg-[var(--content)] border border-[var(--card-border)] cursor-pointer select-none">
              <input type="checkbox" v-model="statusTerminal" class="accent-[var(--primary)]" />
              <span>终态</span>
            </label>
            <button
              @click="submitStatus"
              class="px-3.5 py-1.5 rounded-lg bg-[var(--primary)] text-[var(--primary-foreground)] font-medium cursor-pointer"
            >
              {{ editingStatusId ? '保存' : '添加' }}
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Desktop Preferences & Local Backup -->
    <div class="bg-[var(--card)] border border-[var(--border)] rounded-xl p-4 space-y-4">
      <h2 class="text-sm font-semibold">桌面行为、快捷键与本地数据备份</h2>

      <div class="grid grid-cols-1 md:grid-cols-2 gap-4 text-xs">
        <!-- Hotkey -->
        <div class="p-3.5 rounded-xl bg-[var(--content)] border border-[var(--card-border)] space-y-2.5">
          <div class="flex items-center justify-between">
            <span class="font-semibold flex items-center gap-1.5"><Keyboard :size="14" /> 全局呼出快捷键</span>
            <label class="inline-flex items-center gap-1.5 cursor-pointer select-none">
              <input type="checkbox" v-model="hotkeyEnabled" @change="toggleHotkeyEnabled" class="accent-[var(--primary)]" />
              <span>启用</span>
            </label>
          </div>
          <div class="flex items-center gap-2">
            <input
              :value="recordingHotkey ? '请直接按下组合键（按 Esc 取消）...' : hotkeyDraft"
              readonly
              @focus="recordingHotkey = true"
              @blur="recordingHotkey = false"
              @keydown="handleHotkeyKeydown"
              class="flex-1 bg-[var(--card)] border rounded-lg px-3 py-1.5 font-mono cursor-pointer focus:outline-none"
              :class="recordingHotkey ? 'border-[var(--primary)] ring-2 ring-[var(--primary)]/20' : 'border-[var(--card-border)]'"
            />
            <button
              @click="applyHotkey"
              class="px-3.5 py-1.5 rounded-lg bg-[var(--primary)] text-[var(--primary-foreground)] font-medium cursor-pointer"
            >
              应用
            </button>
          </div>
          <p class="text-[var(--muted-foreground)]">点击输入框后直接按组合键即可录制，应用时会实时校验是否被其他软件占用。</p>
        </div>

        <!-- Tray & Autostart & Theme -->
        <div class="p-3.5 rounded-xl bg-[var(--content)] border border-[var(--card-border)] space-y-3">
          <div class="flex items-center justify-between gap-2">
            <div>
              <div class="font-semibold">关闭窗口时最小化到系统托盘</div>
              <div class="text-[var(--muted-foreground)]">关闭后常驻右下角托盘，随时快捷键呼出</div>
            </div>
            <input
              type="checkbox"
              :checked="store.settings.close_to_tray_flag"
              @change="store.updateCloseBehavior(($event.target as HTMLInputElement).checked)"
              class="accent-[var(--primary)] w-4 h-4 cursor-pointer"
            />
          </div>

          <div class="flex items-center justify-between gap-2 border-t border-[var(--card-border)] pt-2.5">
            <div>
              <div class="font-semibold">开机自动启动</div>
              <div class="text-[var(--muted-foreground)]">登录 Windows 后自动静默驻留托盘（无需管理员权限）</div>
            </div>
            <input
              type="checkbox"
              :checked="store.settings.autostart_flag"
              @change="store.updateAutostart(($event.target as HTMLInputElement).checked)"
              class="accent-[var(--primary)] w-4 h-4 cursor-pointer"
            />
          </div>

          <div class="flex items-center justify-between gap-2 border-t border-[var(--card-border)] pt-2.5">
            <span class="font-semibold">界面外观</span>
            <select
              :value="store.settings.theme_mode"
              @change="store.updateTheme(($event.target as HTMLSelectElement).value as ThemeMode)"
              class="bg-[var(--card)] border border-[var(--card-border)] rounded-lg px-2.5 py-1"
            >
              <option value="system">跟随系统</option>
              <option value="light">浅色模式</option>
              <option value="dark">深色模式</option>
            </select>
          </div>
        </div>
      </div>

      <!-- Data Backup -->
      <div class="flex flex-wrap items-center justify-between gap-3 pt-2 border-t border-[var(--card-border)] text-xs">
        <div class="text-[var(--muted-foreground)]">
          所有数据 100% 存储在你本机，每次写入自动保留上一版安全备份，更换电脑可一键导出迁移。
        </div>
        <div class="flex flex-wrap items-center gap-2">
          <button
            @click="store.openDataDir"
            class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg bg-[var(--content)] border border-[var(--card-border)] hover:border-[var(--primary)] cursor-pointer"
          >
            <FolderOpen :size="14" /> 打开数据目录
          </button>
          <button
            @click="store.exportBackup"
            class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg bg-[var(--content)] border border-[var(--card-border)] hover:border-[var(--primary)] cursor-pointer"
          >
            <Download :size="14" /> 导出备份 (JSON)
          </button>
          <button
            @click="store.importBackup"
            class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg bg-[var(--primary)] text-[var(--primary-foreground)] font-medium hover:opacity-90 cursor-pointer"
          >
            <Upload :size="14" /> 从备份恢复
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

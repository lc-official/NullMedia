<template>
  <div>
    <a-space style="margin-bottom: 16px" align="center">
      <a-typography-title :level="2" style="margin: 0"
        >验证码管理</a-typography-title
      >
      <a-button
        type="primary"
        :disabled="selectedRowKeys.length === 0"
        @click="showCopyModal"
      >
        复制选中 ({{ selectedRowKeys.length }})
      </a-button>
      <a-dropdown :disabled="selectedRowKeys.length === 0">
        <a-button type="default">
          批量操作
          <template #icon>
            <DownOutlined />
          </template>
        </a-button>
        <template #overlay>
          <a-menu>
            <a-menu-item @click="openBatchDeleteConfirm">
              <template #icon>
                <DeleteOutlined />
              </template>
              批量删除
            </a-menu-item>
            <a-menu-item @click="openBatchStatusModal">
              <template #icon>
                <EditOutlined />
              </template>
              批量设置状态
            </a-menu-item>
            <a-menu-item @click="openBatchWhitelistModal">
              <template #icon>
                <StarOutlined />
              </template>
              批量设置白名单
            </a-menu-item>
          </a-menu>
        </template>
      </a-dropdown>
      <a-button @click="showGenerateModal = true"> 生成验证码 </a-button>
    </a-space>

    <a-card bodyStyle="padding: 12px" style="margin-bottom: 16px">
      <a-space wrap>
        <a-button
          :type="selectedProduct === '' ? 'primary' : 'default'"
          @click="selectedProduct = ''"
        >
          全部
        </a-button>
        <a-button
          v-for="product in products"
          :key="product.id"
          :type="selectedProduct === product.id ? 'primary' : 'default'"
          @click="selectedProduct = product.id"
        >
          {{ product.name }}
        </a-button>
      </a-space>
    </a-card>

    <a-table
      :columns="columns"
      :data-source="codes"
      :loading="loading"
      :scroll="{ y: 800 }"
      @scroll="handleScroll"
      :row-selection="{selectedRowKeys, onChange: (selected: Key[]) => {
        selectedRowKeys = selected;
      }}"
      row-key="id"
    >
      <template #bodyCell="{ column, record }">
        <template v-if="column.key === 'code'">
          <a-typography-text copyable>{{ record.code }}</a-typography-text>
        </template>
        <template v-else-if="column.key === 'product_id'">
          {{ getProductName(record.product_id) }}
        </template>
        <template v-else-if="column.key === 'status'">
          <a-tag :color="getStatusColor(record.status)">
            {{ getStatusText(record.status) }}
          </a-tag>
        </template>
        <template v-else-if="column.key === 'is_whitelist'">
          <a-tag :color="record.is_whitelist ? 'purple' : 'default'">
            {{ record.is_whitelist ? "是" : "否" }}
          </a-tag>
        </template>
        <template v-else-if="column.key === 'hwid'">
          <a-typography-text
            v-if="record.hwid"
            copyable
            style="font-family: monospace; font-size: 12px"
          >
            {{ record.hwid }}
          </a-typography-text>
          <span v-else>-</span>
        </template>
        <template v-else-if="column.key === 'created_at'">
          {{ formatDate(record.created_at) }}
        </template>
        <template v-else-if="column.key === 'action'">
          <a-space>
            <a-button type="link" size="small" @click="editCode(record)"
              >编辑</a-button
            >
            <a-popconfirm
              title="确定要删除这个验证码吗？"
              ok-text="确定"
              cancel-text="取消"
              @confirm="deleteCode(record.id)"
            >
              <a-button type="link" size="small" danger>删除</a-button>
            </a-popconfirm>
          </a-space>
        </template>
      </template>
    </a-table>

    <a-modal
      v-model:open="showGenerateModal"
      title="生成验证码"
      @ok="generateCodes"
      @cancel="showGenerateModal = false"
      :confirm-loading="generating"
    >
      <a-form :model="generateForm" layout="vertical">
        <a-form-item label="选择产品" required>
          <a-select
            v-model:value="generateForm.product_id"
            placeholder="请选择产品"
          >
            <a-select-option
              v-for="product in products"
              :key="product.id"
              :value="product.id"
            >
              {{ product.name }}
            </a-select-option>
          </a-select>
        </a-form-item>
        <a-form-item label="生成数量" required>
          <a-input-number
            v-model:value="generateForm.count"
            :min="1"
            :max="1000"
            style="width: 100%"
          />
        </a-form-item>
        <a-form-item label="白名单模式">
          <a-switch v-model:checked="generateForm.is_whitelist" />
          <span style="margin-left: 8px; color: #999"
            >（白名单不验证HWID）</span
          >
        </a-form-item>
      </a-form>
    </a-modal>

    <a-modal
      v-model:open="showEditModal"
      title="编辑验证码"
      @ok="updateCode"
      @cancel="showEditModal = false"
      :confirm-loading="updating"
    >
      <a-form :model="editForm" layout="vertical">
        <a-form-item label="状态">
          <a-select v-model:value="editForm.status">
            <a-select-option value="unused">未使用</a-select-option>
            <a-select-option value="used">已使用</a-select-option>
            <a-select-option value="banned">已禁用</a-select-option>
          </a-select>
        </a-form-item>
        <a-form-item label="白名单模式">
          <a-switch v-model:checked="editForm.is_whitelist" />
          <span style="margin-left: 8px; color: #999"
            >（白名单不验证HWID）</span
          >
        </a-form-item>
        <a-form-item label="备注">
          <a-input v-model:value="editForm.note" placeholder="请输入备注" />
        </a-form-item>
        <a-form-item label="HWID">
          <a-input v-model:value="editForm.hwid" placeholder="请输入HWID" />
        </a-form-item>
      </a-form>
    </a-modal>

    <a-modal
      v-model:open="showCopyModalFlag"
      title="复制验证码"
      :footer="null"
      width="600px"
    >
      <a-alert
        :message="`已选择 ${selectedRowKeys.length} 个验证码`"
        type="info"
        style="margin-bottom: 16px"
      />
      <a-textarea
        :value="selectedCodesText"
        :auto-size="{ minRows: 10, maxRows: 20 }"
        readonly
      />
      <div style="margin-top: 16px; text-align: right">
        <a-space>
          <a-button @click="showCopyModalFlag = false">关闭</a-button>
          <a-button type="primary" @click="copyToClipboard">
            {{ copyButtonText }}
          </a-button>
        </a-space>
      </div>
    </a-modal>

    <a-modal
      v-model:open="showBatchDeleteConfirm"
      title="批量删除"
      @ok="batchDeleteCodes"
      @cancel="showBatchDeleteConfirm = false"
      :confirm-loading="deleting"
    >
      <p>确定要删除选中的 {{ selectedRowKeys.length }} 个验证码吗？</p>
    </a-modal>

    <a-modal
      v-model:open="showBatchStatusModal"
      title="批量设置状态"
      @ok="batchUpdateStatus"
      @cancel="showBatchStatusModal = false"
      :confirm-loading="updating"
    >
      <a-form :model="batchStatusForm" layout="vertical">
        <a-form-item label="状态" required>
          <a-select v-model:value="batchStatusForm.status">
            <a-select-option value="unused">未使用</a-select-option>
            <a-select-option value="used">已使用</a-select-option>
            <a-select-option value="banned">已禁用</a-select-option>
          </a-select>
        </a-form-item>
      </a-form>
    </a-modal>

    <a-modal
      v-model:open="showBatchWhitelistModal"
      title="批量设置白名单"
      @ok="batchUpdateWhitelist"
      @cancel="showBatchWhitelistModal = false"
      :confirm-loading="updating"
    >
      <a-form :model="batchWhitelistForm" layout="vertical">
        <a-form-item label="白名单模式">
          <a-switch v-model:checked="batchWhitelistForm.is_whitelist" />
          <span style="margin-left: 8px; color: #999"
            >（白名单不验证HWID）</span
          >
        </a-form-item>
      </a-form>
    </a-modal>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted, watch } from "vue";
import { message } from "ant-design-vue";
import { productApi } from "../api/product";
import { codeApi } from "../api/code";
import type { Product, Code, CodeStatus } from "../types";
import type { TableColumnType } from "ant-design-vue";
import { Key, TableRowSelection } from "ant-design-vue/es/table/interface";
import {
  DownOutlined,
  DeleteOutlined,
  EditOutlined,
  StarOutlined,
} from "@ant-design/icons-vue";

const products = ref<Product[]>([]);
const codes = ref<Code[]>([]);
const selectedProduct = ref("");
const selectedRowKeys = ref<Key[]>([]);
const loading = ref(false);
const loadingMore = ref(false);
const showGenerateModal = ref(false);
const showEditModal = ref(false);
const showCopyModalFlag = ref(false);
const showBatchDeleteConfirm = ref(false);
const showBatchStatusModal = ref(false);
const showBatchWhitelistModal = ref(false);
const editingCode = ref<Code | null>(null);
const generating = ref(false);
const updating = ref(false);
const deleting = ref(false);
const copyButtonText = ref("复制到剪贴板");
const lastId = ref<string | undefined>(undefined);
const limit = ref(20);
const hasMore = ref(true);

const batchStatusForm = reactive({
  status: "unused" as CodeStatus,
});

const batchWhitelistForm = reactive({
  is_whitelist: false,
});
const statusWeight: Record<CodeStatus, number> = {
  unused: 0,
  used: 1,
  banned: 2,
};
const columns: TableColumnType[] = [
  { title: "验证码", dataIndex: "code", key: "code", width: 180 },
  { title: "产品", dataIndex: "product_id", key: "product_id", width: 120 },
  {
    title: "状态",
    dataIndex: "status",
    key: "status",
    width: 100,
    sorter: {
      compare: (a: Code, b: Code) => {
        return statusWeight[a.status] - statusWeight[b.status];
      },
      multiple: 2,
    },
    filters: [
      {
        text: "未使用",
        value: "unused",
      },
      {
        text: "已使用",
        value: "used",
      },
      {
        text: "已禁用",
        value: "banned",
      },
    ],
    onFilter: (value: string | number | boolean, record: Code) =>
      record.status === value,
  },
  {
    title: "白名单",
    dataIndex: "is_whitelist",
    key: "is_whitelist",
    width: 100,
    sorter: {
      compare: (a: Code, b: Code) => {
        return a.is_whitelist ? -1 : 1;
      },
      multiple: 1,
    },
    filters: [
      {
        text: "白名单",
        value: true,
      },
      {
        text: "非白名单",
        value: false,
      },
    ],
    onFilter: (value: string | number | boolean, record: Code) =>
      record.is_whitelist === value,
  },
  { title: "HWID", dataIndex: "hwid", key: "hwid", width: 200 },
  { title: "备注", dataIndex: "note", key: "note", width: 200, ellipsis: true },
  {
    title: "创建时间",
    dataIndex: "created_at",
    key: "created_at",
    width: 180,
    sorter: {
      compare: (a: Code, b: Code) => {
        return (
          new Date(a.created_at).getTime() - new Date(b.created_at).getTime()
        );
      },
      multiple: 3,
    },
  },
  { title: "操作", key: "action", width: 120, fixed: "right" },
];

const generateForm = reactive({
  product_id: "",
  count: 10,
  is_whitelist: false,
});

const editForm = reactive({
  status: "unused" as CodeStatus,
  is_whitelist: false,
  note: "",
  hwid: "",
});

const selectedCodesText = computed(() => {
  const selected = codes.value.filter((c) =>
    selectedRowKeys.value.includes(c.id)
  );
  return selected.map((c) => c.code).join("\n");
});

onMounted(async (): Promise<void> => {
  await loadProducts();
  await loadCodes();
});

watch(selectedProduct, (): void => {
  loadCodes(true);
  selectedRowKeys.value = [];
});

async function loadProducts(): Promise<void> {
  try {
    const res = await productApi.getAll();
    products.value = res.products || [];
  } catch (err) {
    console.error("Failed to load products:", err);
  }
}

async function loadCodes(reset: boolean = false): Promise<void> {
  if (reset) {
    loading.value = true;
    codes.value = [];
    lastId.value = undefined;
    hasMore.value = true;
  } else {
    loadingMore.value = true;
  }
  try {
    const res = await codeApi.getAll(
      selectedProduct.value || undefined,
      lastId.value,
      limit.value
    );
    if (reset) {
      codes.value = res.codes || [];
    } else {
      codes.value = [...codes.value, ...(res.codes || [])];
    }
    hasMore.value = res.has_more || false;
    // 更新 lastId 为最后一条记录的 ID
    if (res.codes && res.codes.length > 0) {
      lastId.value = res.codes[res.codes.length - 1].id;
    }
  } catch (err) {
    console.error("Failed to load codes:", err);
  } finally {
    loading.value = false;
    loadingMore.value = false;
  }
}

async function generateCodes(): Promise<void> {
  if (!generateForm.product_id) {
    message.warning("请选择产品");
    return;
  }

  generating.value = true;
  try {
    await codeApi.generate(
      generateForm.product_id,
      generateForm.count,
      generateForm.is_whitelist
    );
    message.success("生成成功");
    showGenerateModal.value = false;
    generateForm.product_id = "";
    generateForm.count = 10;
    generateForm.is_whitelist = false;
    loadCodes(true);
  } catch (err) {
    console.error("Failed to generate codes:", err);
    message.error("生成失败");
  } finally {
    generating.value = false;
  }
}

function editCode(code: Code): void {
  editingCode.value = code;
  editForm.status = code.status;
  editForm.is_whitelist = code.is_whitelist;
  editForm.note = code.note || "";
  editForm.hwid = code.hwid || "";
  showEditModal.value = true;
}

async function updateCode(): Promise<void> {
  if (!editingCode.value) return;

  updating.value = true;
  try {
    await codeApi.update(editingCode.value.id, {
      status: editForm.status,
      is_whitelist: editForm.is_whitelist,
      note: editForm.note,
      hwid: editForm.hwid,
    });
    message.success("更新成功");
    showEditModal.value = false;
    loadCodes(true);
  } catch (err) {
    console.error("Failed to update code:", err);
    message.error("更新失败");
  } finally {
    updating.value = false;
  }
}

async function deleteCode(id: string): Promise<void> {
  try {
    await codeApi.delete(id);
    message.success("删除成功");
    loadCodes(true);
    selectedRowKeys.value = selectedRowKeys.value.filter((k) => k !== id);
  } catch (err) {
    console.error("Failed to delete code:", err);
    message.error("删除失败");
  }
}

function showCopyModal(): void {
  if (selectedRowKeys.value.length === 0) return;
  showCopyModalFlag.value = true;
  copyButtonText.value = "复制到剪贴板";
}

async function copyToClipboard(): Promise<void> {
  try {
    await navigator.clipboard.writeText(selectedCodesText.value);
    copyButtonText.value = "已复制!";
    message.success("复制成功");
    setTimeout(() => {
      copyButtonText.value = "复制到剪贴板";
    }, 2000);
  } catch (err) {
    console.error("Failed to copy:", err);
    message.error("复制失败");
  }
}

function getProductName(productId: string): string {
  const product = products.value.find((p) => p.id === productId);
  return product?.name || productId;
}

function getStatusColor(status: CodeStatus): string {
  const colors: Record<CodeStatus, string> = {
    unused: "success",
    used: "processing",
    banned: "error",
  };
  return colors[status] || "default";
}

function getStatusText(status: CodeStatus): string {
  const texts: Record<CodeStatus, string> = {
    unused: "未使用",
    used: "已使用",
    banned: "已禁用",
  };
  return texts[status] || status;
}

function formatDate(dateStr: string): string {
  return new Date(dateStr).toLocaleString("zh-CN");
}

function openBatchDeleteConfirm(): void {
  if (selectedRowKeys.value.length === 0) return;
  showBatchDeleteConfirm.value = true;
}

async function batchDeleteCodes(): Promise<void> {
  if (selectedRowKeys.value.length === 0) return;

  deleting.value = true;
  try {
    for (const id of selectedRowKeys.value) {
      await codeApi.delete(id as string);
    }
    message.success(
      `删除成功，共删除 ${selectedRowKeys.value.length} 个验证码`
    );
    showBatchDeleteConfirm.value = false;
    loadCodes(true);
    selectedRowKeys.value = [];
  } catch (err) {
    console.error("Failed to batch delete codes:", err);
    message.error("批量删除失败");
  } finally {
    deleting.value = false;
  }
}

function openBatchStatusModal(): void {
  if (selectedRowKeys.value.length === 0) return;
  showBatchStatusModal.value = true;
}

async function batchUpdateStatus(): Promise<void> {
  if (selectedRowKeys.value.length === 0) return;

  updating.value = true;
  try {
    for (const id of selectedRowKeys.value) {
      await codeApi.update(id as string, {
        status: batchStatusForm.status,
      });
    }
    message.success(
      `状态更新成功，共更新 ${selectedRowKeys.value.length} 个验证码`
    );
    showBatchStatusModal.value = false;
    loadCodes(true);
  } catch (err) {
    console.error("Failed to batch update status:", err);
    message.error("批量更新状态失败");
  } finally {
    updating.value = false;
  }
}

function openBatchWhitelistModal(): void {
  if (selectedRowKeys.value.length === 0) return;
  showBatchWhitelistModal.value = true;
}

async function batchUpdateWhitelist(): Promise<void> {
  if (selectedRowKeys.value.length === 0) return;

  updating.value = true;
  try {
    for (const id of selectedRowKeys.value) {
      await codeApi.update(id as string, {
        is_whitelist: batchWhitelistForm.is_whitelist,
      });
    }
    message.success(
      `白名单设置成功，共更新 ${selectedRowKeys.value.length} 个验证码`
    );
    showBatchWhitelistModal.value = false;
    loadCodes(true);
  } catch (err) {
    console.error("Failed to batch update whitelist:", err);
    message.error("批量设置白名单失败");
  } finally {
    updating.value = false;
  }
}

function handleScroll(e: any): void {
  const { target } = e;
  const { scrollTop, scrollHeight, clientHeight } = target;
  const scrollPercentage = (scrollTop + clientHeight) / scrollHeight;
  if (scrollPercentage > 0.9 && hasMore.value && !loadingMore.value) {
    loadCodes(false);
  }
}
</script>

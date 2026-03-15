<template>
  <div>
    <a-space style="margin-bottom: 16px" align="center">
      <a-typography-title :level="2" style="margin: 0"
        >产品管理</a-typography-title
      >
      <a-button type="primary" @click="showCreateModal = true">
        新建产品
      </a-button>
    </a-space>

    <a-table
      :columns="columns"
      :data-source="products"
      :loading="loading"
      row-key="id"
    >
      <template #bodyCell="{ column, record }">
        <template v-if="column.key === 'id'">
          {{ record.id }}
        </template>
        <template v-else-if="column.key === 'status'">
          <a-tag :color="record.status ? 'success' : 'error'">
            {{ record.status ? "启用" : "禁用" }}
          </a-tag>
        </template>
        <template v-else-if="column.key === 'created_at'">
          {{ formatDate(record.created_at) }}
        </template>
        <template v-else-if="column.key === 'action'">
          <a-space>
            <a-button type="link" size="small" @click="editProduct(record)"
              >编辑</a-button
            >
            <a-popconfirm
              title="确定要删除这个产品吗？"
              ok-text="确定"
              cancel-text="取消"
              @confirm="deleteProduct(record.id)"
            >
              <a-button type="link" size="small" danger>删除</a-button>
            </a-popconfirm>
          </a-space>
        </template>
      </template>
    </a-table>

    <a-modal
      v-model:open="showCreateModal"
      :title="editingProduct ? '编辑产品' : '新建产品'"
      @ok="saveProduct"
      @cancel="closeModal"
      :confirm-loading="saving"
    >
      <a-form :model="form" layout="vertical">
        <a-form-item label="名称" required>
          <a-input v-model:value="form.name" placeholder="请输入产品名称" />
        </a-form-item>
        <a-form-item label="描述">
          <a-textarea
            v-model:value="form.description"
            placeholder="请输入产品描述"
            :rows="3"
          />
        </a-form-item>
        <a-form-item v-if="editingProduct" label="状态">
          <a-switch
            v-model:checked="form.status"
            checked-children="启用"
            un-checked-children="禁用"
          />
        </a-form-item>
      </a-form>
    </a-modal>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from "vue";
import { productApi } from "../api/product";
import type { Product } from "../types";

const products = ref<Product[]>([]);
const loading = ref(false);
const showCreateModal = ref(false);
const editingProduct = ref<Product | null>(null);
const saving = ref(false);

const columns = [
  { title: "ID", dataIndex: "id", key: "id", width: 400 },
  { title: "名称", dataIndex: "name", key: "name" },
  { title: "描述", dataIndex: "description", key: "description", width: 500 },
  { title: "状态", dataIndex: "status", key: "status" },
  { title: "创建时间", dataIndex: "created_at", key: "created_at" },
  { title: "操作", key: "action", width: 150 },
];

const form = reactive({
  name: "",
  description: "",
  status: true,
});

onMounted((): void => {
  loadProducts();
});

async function loadProducts(): Promise<void> {
  loading.value = true;
  try {
    const res = await productApi.getAll();
    products.value = res.products || [];
  } catch (err) {
    console.error("Failed to load products:", err);
  } finally {
    loading.value = false;
  }
}

function editProduct(product: Product): void {
  editingProduct.value = product;
  form.name = product.name;
  form.description = product.description;
  form.status = product.status;
  showCreateModal.value = true;
}

async function saveProduct(): Promise<void> {
  saving.value = true;
  try {
    if (editingProduct.value) {
      await productApi.update(editingProduct.value.id, {
        name: form.name,
        description: form.description,
        status: form.status,
      });
    } else {
      await productApi.create({
        name: form.name,
        description: form.description,
      });
    }
    closeModal();
    loadProducts();
  } catch (err) {
    console.error("Failed to save product:", err);
  } finally {
    saving.value = false;
  }
}

async function deleteProduct(id: string): Promise<void> {
  try {
    await productApi.delete(id);
    loadProducts();
  } catch (err) {
    console.error("Failed to delete product:", err);
  }
}

function closeModal(): void {
  showCreateModal.value = false;
  editingProduct.value = null;
  form.name = "";
  form.description = "";
  form.status = true;
}

function formatDate(dateStr: string): string {
  return new Date(dateStr).toLocaleString("zh-CN");
}
</script>

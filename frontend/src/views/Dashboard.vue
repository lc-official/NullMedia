<template>
  <div>
    <a-typography-title :level="2">仪表盘</a-typography-title>

    <a-row :gutter="16" style="margin-bottom: 24px">
      <a-col :span="8">
        <a-card>
          <a-statistic title="产品总数" :value="stats.products">
            <template #prefix>
              <AppstoreOutlined />
            </template>
          </a-statistic>
        </a-card>
      </a-col>
      <a-col :span="8">
        <a-card>
          <a-statistic title="验证码总数" :value="stats.codes">
            <template #prefix>
              <KeyOutlined />
            </template>
          </a-statistic>
        </a-card>
      </a-col>
      <a-col :span="8">
        <a-card>
          <a-statistic title="已使用验证码" :value="stats.usedCodes">
            <template #prefix>
              <CheckCircleOutlined />
            </template>
          </a-statistic>
        </a-card>
      </a-col>
    </a-row>

    <a-card title="近7天验证码使用情况" style="margin-bottom: 24px">
      <a-spin :spinning="loading">
        <div style="height: 300px">
          <Line :data="chartData" :options="chartOptions" />
        </div>
      </a-spin>
    </a-card>

    <a-card title="快速操作">
      <a-space>
        <a-button type="primary" @click="$router.push('/products')">
          管理产品
        </a-button>
        <a-button @click="$router.push('/codes')"> 生成验证码 </a-button>
      </a-space>
    </a-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed } from "vue";
import { productApi } from "../api/product";
import { codeApi } from "../api/code";
import {
  AppstoreOutlined,
  KeyOutlined,
  CheckCircleOutlined,
} from "@ant-design/icons-vue";
import { Line } from "vue-chartjs";
import {
  Chart as ChartJS,
  CategoryScale,
  LinearScale,
  PointElement,
  LineElement,
  Title,
  Tooltip,
  Legend,
} from "chart.js";

// 注册 Chart.js 组件
ChartJS.register(
  CategoryScale,
  LinearScale,
  PointElement,
  LineElement,
  Title,
  Tooltip,
  Legend
);

interface Stats {
  products: number;
  codes: number;
  usedCodes: number;
}

interface UsageStats {
  time: string;
  products: Record<string, number>;
}

const stats = ref<Stats>({
  products: 0,
  codes: 0,
  usedCodes: 0,
});

const loading = ref(false);
const usageStats = ref<UsageStats[]>([]);
const products = ref<Array<{ id: string; name: string }>>([]);

// 生成随机颜色
function generateColors(count: number) {
  const colors = [
    "rgba(255, 99, 132, 0.7)",
    "rgba(54, 162, 235, 0.7)",
    "rgba(255, 206, 86, 0.7)",
    "rgba(75, 192, 192, 0.7)",
    "rgba(153, 102, 255, 0.7)",
    "rgba(255, 159, 64, 0.7)",
    "rgba(199, 199, 199, 0.7)",
  ];
  return Array.from({ length: count }, (_, i) => colors[i % colors.length]);
}

const chartData = computed(() => {
  const labels = usageStats.value.map((item) => item.time);
  const productIds = Array.from(
    new Set(usageStats.value.flatMap((item) => Object.keys(item.products)))
  );
  const colors = generateColors(productIds.length);

  const datasets = productIds.map((productId, index) => {
    // 尝试获取产品名称
    const product = products.value.find((p) => p.id === productId);
    const productName = product ? product.name : `产品 ${index + 1}`;

    return {
      label: productName,
      data: usageStats.value.map((item) => item.products[productId] || 0),
      borderColor: colors[index],
      backgroundColor: colors[index],
      tension: 0.1,
    };
  });

  return {
    labels,
    datasets,
  };
});

const chartOptions = {
  responsive: true,
  maintainAspectRatio: false,
  plugins: {
    legend: {
      position: "top" as const,
    },
    title: {
      display: false,
    },
  },
  scales: {
    y: {
      beginAtZero: true,
      title: {
        display: true,
        text: "使用次数",
      },
    },
    x: {
      title: {
        display: true,
        text: "日期",
      },
    },
  },
};

onMounted(async (): Promise<void> => {
  loading.value = true;
  try {
    const [productsRes, codesRes, usageRes] = await Promise.all([
      productApi.getAll(),
      codeApi.getAll(),
      codeApi.getUsageStats(7),
    ]);

    // 加载产品数据
    products.value = productsRes.products || [];

    // 加载统计数据
    stats.value.products = productsRes.products?.length || 0;
    stats.value.codes = codesRes.codes?.length || 0;
    stats.value.usedCodes =
      codesRes.codes?.filter((c) => c.status === "used").length || 0;

    // 加载使用统计数据
    usageStats.value = usageRes.stats || [];
  } catch (err) {
    console.error("Failed to load stats:", err);
  } finally {
    loading.value = false;
  }
});
</script>

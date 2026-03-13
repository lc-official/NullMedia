<template>
  <div class="login-container">
    <a-card class="login-card" title="Next Media 管理平台">
      <a-form :model="formState" @finish="handleLogin" layout="vertical">
        <a-form-item
          name="username"
          label="用户名"
          :rules="[{ required: true, message: '请输入用户名' }]"
        >
          <a-input
            v-model:value="formState.username"
            placeholder="请输入用户名"
            size="large"
          />
        </a-form-item>

        <a-form-item
          name="password"
          label="密码"
          :rules="[{ required: true, message: '请输入密码' }]"
        >
          <a-input-password
            v-model:value="formState.password"
            placeholder="请输入密码"
            size="large"
          />
        </a-form-item>

        <a-form-item v-if="error">
          <a-alert :message="error" type="error" show-icon />
        </a-form-item>

        <a-form-item>
          <a-button
            type="primary"
            html-type="submit"
            :loading="loading"
            block
            size="large"
          >
            登录
          </a-button>
        </a-form-item>
      </a-form>

      <div class="login-hint">
        <a-typography-text type="secondary">
          默认账号: admin / admin123
        </a-typography-text>
      </div>
    </a-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive } from "vue";
import { useRouter } from "vue-router";
import { useAuthStore } from "../stores/auth";
import { message } from "ant-design-vue";

const router = useRouter();
const authStore = useAuthStore();

const formState = reactive({
  username: "",
  password: "",
});
const loading = ref(false);
const error = ref("");

async function handleLogin(): Promise<void> {
  loading.value = true;
  error.value = "";

  try {
    const response = await authStore.login(formState.username, formState.password);
    // 检查是否是首次登录
    if (response.user.is_first_login) {
      message.success("登录成功，首次登录请设置新密码");
      router.push("/first-login");
    } else {
      message.success("登录成功");
      router.push("/");
    }
  } catch (err: unknown) {
    const axiosError = err as { response?: { data?: { error?: string } } };
    const errorMessage = axiosError.response?.data?.error || "登录失败，请检查用户名和密码";
    error.value = errorMessage;
    message.error(errorMessage);
  } finally {
    loading.value = false;
  }
}
</script>

<style scoped>
.login-container {
  min-height: 100vh;
  display: flex;
  justify-content: center;
  align-items: center;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
}

.login-card {
  width: 400px;
  box-shadow: 0 8px 24px rgba(0, 0, 0, 0.15);
}

.login-hint {
  text-align: center;
  margin-top: 16px;
}
</style>

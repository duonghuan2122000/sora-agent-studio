import { ref } from 'vue'
import {
  DeleteConnection,
  ListConnections,
  ListRemoteModels,
  SaveConnection,
  SetDefaultConnection,
  TestConnection,
} from '../../bindings/sora-agent-studio/core/app'
import type { ModelConnection as WailsModelConnection } from '../../bindings/sora-agent-studio/core/pkg/types/models'
import type { ConnectionTestResult, ModelConnection, RemoteModel } from '../shared/types'

function toWailsConnection(conn: ModelConnection): WailsModelConnection {
  return conn
}

// Binding v3 gõ kiểu mảng Go slice là `T[] | null` (JSON null khi rỗng/nil) — shared/types.ts
// (hợp đồng dùng chung, không đổi) luôn không-null, nên chuẩn hoá null → [] ngay ở biên IPC.
function fromWailsConnection(conn: WailsModelConnection): ModelConnection {
  return { ...conn, availableModels: conn.availableModels ?? [] }
}

/**
 * Composable quản lý CRUD kết nối model/provider qua IPC thật (S-02).
 * Dùng cho tab "Model & Provider" của CaiDatView (S-01/S-03).
 */
export function useConnections() {
  const connections = ref<ModelConnection[]>([])
  const loading = ref(false)
  const error = ref<string | null>(null)

  async function refresh() {
    loading.value = true
    error.value = null
    try {
      connections.value = ((await ListConnections()) ?? []).map(fromWailsConnection)
    } catch (e) {
      error.value = e instanceof Error ? e.message : String(e)
    } finally {
      loading.value = false
    }
  }

  async function save(conn: ModelConnection) {
    const saved = await SaveConnection(toWailsConnection(conn))
    await refresh()
    return fromWailsConnection(saved)
  }

  async function remove(id: number) {
    await DeleteConnection(id)
    await refresh()
  }

  async function setDefault(id: number) {
    await SetDefaultConnection(id)
    await refresh()
  }

  async function testConnection(conn: ModelConnection): Promise<ConnectionTestResult> {
    return TestConnection(toWailsConnection(conn))
  }

  async function listRemoteModels(conn: ModelConnection): Promise<RemoteModel[]> {
    return (await ListRemoteModels(toWailsConnection(conn))) ?? []
  }

  return {
    connections,
    loading,
    error,
    refresh,
    save,
    remove,
    setDefault,
    testConnection,
    listRemoteModels,
  }
}

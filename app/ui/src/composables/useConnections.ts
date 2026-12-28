import { ref } from 'vue'
import {
  DeleteConnection,
  ListConnections,
  ListRemoteModels,
  SaveConnection,
  SetDefaultConnection,
  TestConnection,
} from '../../wailsjs/go/main/App'
import type { ConnectionTestResult, ModelConnection, RemoteModel } from '../shared/types'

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
      connections.value = await ListConnections()
    } catch (e) {
      error.value = e instanceof Error ? e.message : String(e)
    } finally {
      loading.value = false
    }
  }

  async function save(conn: ModelConnection) {
    const saved = await SaveConnection(conn)
    await refresh()
    return saved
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
    return TestConnection(conn)
  }

  async function listRemoteModels(conn: ModelConnection): Promise<RemoteModel[]> {
    return ListRemoteModels(conn)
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

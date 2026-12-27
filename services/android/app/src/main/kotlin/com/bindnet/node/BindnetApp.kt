package com.bindnet.node

import android.app.Application
import com.bindnet.node.control.ControlCenter
import com.bindnet.node.files.FileExchange
import com.bindnet.node.notify.PairingNotice
import com.bindnet.node.state.NodeRepository
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch

class BindnetApp : Application() {
    val node: NodeRepository by lazy { NodeRepository(this) }
    val files: FileExchange by lazy { FileExchange(this, node) }
    val control: ControlCenter by lazy { ControlCenter(this, node) }

    override fun onCreate() {
        super.onCreate()
        val notice = PairingNotice(this)
        // O pedido do computador também vai para as notificações, e sai quando for respondido.
        CoroutineScope(Dispatchers.IO).launch { node.incoming.collect(notice::show) }
    }
}

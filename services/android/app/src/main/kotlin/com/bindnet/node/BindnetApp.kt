package com.bindnet.node

import android.app.Application
import com.bindnet.node.files.FileExchange

class BindnetApp : Application() {
    val node: NodeRepository by lazy { NodeRepository(this) }
    val files: FileExchange by lazy { FileExchange(this, node) }
}

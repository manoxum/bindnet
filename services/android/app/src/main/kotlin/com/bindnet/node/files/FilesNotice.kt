package com.bindnet.node.files

import android.app.Notification
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.content.Context
import android.content.Intent
import com.bindnet.node.MainActivity
import com.bindnet.node.R
import com.bindnet.node.core.PhoneFile

/** Aviso de que o computador enviou ficheiros. */
class FilesNotice(private val context: Context) {
    private val manager = context.getSystemService(NotificationManager::class.java).apply {
        createNotificationChannel(NotificationChannel(CHANNEL, "Ficheiros recebidos", NotificationManager.IMPORTANCE_DEFAULT))
    }

    fun show(files: List<PhoneFile>, peer: String) {
        val open = Intent(context, MainActivity::class.java).setAction(MainActivity.SHOW_FILES)
        val notification = Notification.Builder(context, CHANNEL)
            .setSmallIcon(R.drawable.ic_status)
            .setContentTitle(if (files.size == 1) "$peer enviou um ficheiro" else "$peer enviou ${files.size} ficheiros")
            .setContentText(files.joinToString { it.name })
            .setContentIntent(PendingIntent.getActivity(context, 2, open, PendingIntent.FLAG_IMMUTABLE))
            .setAutoCancel(true)
            .build()
        manager.notify(ID, notification)
    }

    private companion object {
        const val ID = 2
        const val CHANNEL = "files"
    }
}

package io.github.ilyasturki.ordo.compose.core

import io.github.ilyasturki.ordo.compose.model.Answer
import io.github.ilyasturki.ordo.compose.model.json
import io.github.ilyasturki.ordo.core.ordocore.Ordocore
import kotlinx.serialization.json.JsonObject

// The calls of internal/core, JSON strings in and out; not safe for concurrent use. The markdown ones count UTF-16 units.
interface CoreApi {
    fun open(raw: String): String
    fun perform(pid: String, op: String): String
    fun replay(pid: String, op: String): String
    fun project(pid: String): String
    fun close(pid: String)
    fun tokenize(text: String): String
    fun render(text: String): String
    fun counts(text: String): String
    fun markdownEdit(op: String, text: String, start: Int, end: Int, arg: String): String
}

class GoCore : CoreApi {
    private val core = Ordocore.new_().also { check(it.setShape(6)) }

    override fun open(raw: String): String = core.open(raw)
    override fun perform(pid: String, op: String): String = core.perform(pid, op)
    override fun replay(pid: String, op: String): String = core.replay(pid, op)
    override fun project(pid: String): String = core.project(pid)
    override fun close(pid: String) = core.close(pid)
    override fun tokenize(text: String): String = core.tokenize(text)
    override fun render(text: String): String = core.render(text)
    override fun counts(text: String): String = core.counts(text)
    override fun markdownEdit(op: String, text: String, start: Int, end: Int, arg: String): String =
        core.markdownEdit(op, text, start.toLong(), end.toLong(), arg)
}

fun CoreApi.perform(pid: String, op: JsonObject): Answer =
    json.decodeFromString(Answer.serializer(), perform(pid, op.toString()))

fun CoreApi.replay(pid: String, op: JsonObject): Answer =
    json.decodeFromString(Answer.serializer(), replay(pid, op.toString()))

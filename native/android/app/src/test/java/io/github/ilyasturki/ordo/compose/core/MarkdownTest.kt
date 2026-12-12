package io.github.ilyasturki.ordo.compose.core

import io.github.ilyasturki.ordo.compose.sync.PipeCore
import kotlinx.serialization.json.Json
import kotlinx.serialization.json.JsonArray
import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.int
import kotlinx.serialization.json.jsonArray
import kotlinx.serialization.json.jsonObject
import kotlinx.serialization.json.jsonPrimitive
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Test
import java.io.File

// testdata/markdown holds the expected output the Go package, the web app and this one share.
class MarkdownTest {
    private val core = PipeCore()

    @After
    fun close() = core.close()

    private fun fixture(name: String): JsonArray {
        val repo = File(System.getProperty("ordo.repo") ?: error("run through gradle: ordo.repo is unset"))
        return Json.parseToJsonElement(File(repo, "testdata/markdown/$name").readText()).jsonArray
    }

    private fun parse(raw: String): JsonObject = Json.parseToJsonElement(raw).jsonObject

    @Test
    fun tokenizesAndRendersAsTheFixturesSay() {
        for (case in fixture("tokenize.json").map { it.jsonObject }) {
            val text = case["text"]!!.jsonPrimitive.content
            val name = case["name"]!!.jsonPrimitive.content
            assertEquals(name, case["doc"], parse(core.tokenize(text)))
            assertEquals(name, case["rendered"], parse(core.render(text)))
            val counts = parse(core.counts(text))
            assertEquals(name, case["done"]?.jsonPrimitive?.int ?: 0, counts["done"]!!.jsonPrimitive.int)
            assertEquals(name, case["total"]?.jsonPrimitive?.int ?: 0, counts["total"]!!.jsonPrimitive.int)
        }
    }

    @Test
    fun editsAsTheFixturesSay() {
        for (case in fixture("edit.json").map { it.jsonObject }) {
            val got = core.markdownEdit(
                case["op"]!!.jsonPrimitive.content,
                case["text"]!!.jsonPrimitive.content,
                case["start"]!!.jsonPrimitive.int,
                case["end"]!!.jsonPrimitive.int,
                case["arg"]?.jsonPrimitive?.content ?: "",
            )
            assertEquals(case["name"]!!.jsonPrimitive.content, case["result"], parse(got))
        }
    }
}

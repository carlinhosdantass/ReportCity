package br.ufrn.reportcity.architecture

import com.tngtech.archunit.core.importer.ClassFileImporter
import com.tngtech.archunit.core.importer.ImportOption
import com.tngtech.archunit.lang.ArchRule
import com.tngtech.archunit.lang.syntax.ArchRuleDefinition.noClasses
import kotlin.test.Test
import kotlin.test.assertTrue

class ArchitectureTest {
    private val classes = ClassFileImporter()
        .withImportOption(ImportOption.DoNotIncludeTests())
        .importPackages("br.ufrn.reportcity")

    @Test
    fun `domain does not depend on frameworks database grpc or adapters`() = domainRule.check(classes)

    @Test
    fun `http adapter does not access database adapter`() =
        noClasses().that().resideInAPackage("..adapters.http..")
            .should().dependOnClassesThat()
            .resideInAnyPackage("..adapters.database..", "org.jetbrains.exposed..", "java.sql..")
            .check(classes)

    @Test
    fun `domain rule detects a deliberate violation`() {
        val fixture = ClassFileImporter().importPackages("br.ufrn.reportcity.architecture.violation")
        assertTrue(domainRule.evaluate(fixture).hasViolation())
    }

    companion object {
        val domainRule: ArchRule = noClasses().that().resideInAPackage("..domain..")
            .should().dependOnClassesThat().resideInAnyPackage(
                "io.ktor..", "org.jetbrains.exposed..", "java.sql..", "javax.sql..",
                "com.zaxxer..", "org.flywaydb..", "..adapters..", "io.grpc..",
                "com.google.protobuf..", "br.ufrn.reportcity.priority.v1..",
            )
    }
}

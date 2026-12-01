package br.ufrn.reportcity.adapters.database

import br.ufrn.reportcity.application.ReportCityService
import br.ufrn.reportcity.application.ResourceConflict
import br.ufrn.reportcity.domain.CategoryData
import br.ufrn.reportcity.domain.IssueData
import br.ufrn.reportcity.domain.PriorityAnalysis
import br.ufrn.reportcity.domain.PriorityCalculator
import kotlinx.coroutines.runBlocking
import org.jetbrains.exposed.v1.jdbc.Database
import org.testcontainers.postgresql.PostgreSQLContainer
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertFailsWith

class PostgresIntegrationTest {
    companion object {
        private val postgres = PostgreSQLContainer("postgres:17-alpine").apply { start() }
    }

    @Test
    fun `crud relationship filter and pagination work with real postgres`() = runBlocking {
        val dataSource = createDataSource(DatabaseConfig(postgres.jdbcUrl, postgres.username, postgres.password))
        try {
            migrate(dataSource)
            val database = Database.connect(dataSource)
            val service = ReportCityService(
                PostgresCategoryRepository(database),
                PostgresIssueRepository(database),
                PriorityCalculator { PriorityAnalysis("HIGH", 50, true) },
            )

            val lighting = service.createCategory(CategoryData("Lighting"))
            val roads = service.createCategory(CategoryData("Roads"))
            val first = service.createIssue(IssueData("Dark street", "No lights", "Center", lighting.id))
            service.createIssue(IssueData("Large hole", "Risk of accident", "Center", roads.id))
            val third = service.createIssue(IssueData("Broken lamp", "Lamp is off", "North", lighting.id))

            assertEquals("HIGH", service.findIssue(first.id).priority)
            assertEquals(listOf(first.id), service.listIssues(0, 1, lighting.id).map { it.id })
            assertEquals(listOf(third.id), service.listIssues(1, 1, lighting.id).map { it.id })

            val updated = service.updateIssue(
                first.id,
                IssueData("Entire street dark", "All lamps are off", "Center", lighting.id),
            )
            assertEquals("Entire street dark", updated.title)
            assertFailsWith<ResourceConflict> { service.deleteCategory(lighting.id) }

            service.deleteIssue(first.id)
            service.deleteIssue(third.id)
            service.deleteCategory(lighting.id)
            assertEquals(null, service.listCategories().find { it.id == lighting.id })
        } finally {
            dataSource.close()
        }
    }
}

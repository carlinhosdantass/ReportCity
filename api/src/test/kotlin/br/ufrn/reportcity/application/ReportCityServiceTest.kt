package br.ufrn.reportcity.application

import br.ufrn.reportcity.adapters.memory.InMemoryCategoryRepository
import br.ufrn.reportcity.adapters.memory.InMemoryIssueRepository
import br.ufrn.reportcity.domain.CategoryData
import br.ufrn.reportcity.domain.IssueData
import br.ufrn.reportcity.domain.PriorityAnalysis
import br.ufrn.reportcity.domain.PriorityCalculator
import kotlinx.coroutines.runBlocking
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertFailsWith

class ReportCityServiceTest {
    private val categories = InMemoryCategoryRepository()
    private val issues = InMemoryIssueRepository()
    private val calculator = PriorityCalculator { PriorityAnalysis("HIGH", 55, true) }
    private val service = ReportCityService(categories, issues, calculator)

    @Test
    fun `creates an issue with calculated priority`() = runBlocking {
        val category = service.createCategory(CategoryData("Roads"))
        val issue = service.createIssue(IssueData("Large hole", "Risk of accident", "Center", category.id))
        assertEquals("HIGH", issue.priority)
    }

    @Test
    fun `rejects deleting a category that has issues`() = runBlocking {
        val category = service.createCategory(CategoryData("Lighting"))
        service.createIssue(IssueData("Dark street", "Street without lights", "Center", category.id))
        assertFailsWith<ResourceConflict> { service.deleteCategory(category.id) }
    }

    @Test
    fun `validates pagination`() = runBlocking {
        assertFailsWith<InvalidInput> { service.listIssues(-1, 10, null) }
        assertFailsWith<InvalidInput> { service.listIssues(0, 101, null) }
    }
}

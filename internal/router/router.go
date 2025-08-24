package router

import (
	"backend-app/internal/handler"
	"backend-app/internal/middleware"
	"backend-app/internal/repository"
	"backend-app/internal/service"
	"backend-app/pkg/database"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// SetupRouter 配置并返回 Gin 路由引擎
func SetupRouter() *gin.Engine {
	r := gin.New()

	// 配置 CORS
	config := cors.DefaultConfig()
	config.AllowAllOrigins = true
	config.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "PATCH", "OPTIONS"}
	config.AllowHeaders = []string{"Origin", "Content-Length", "Content-Type", "Authorization", "Accept", "Cache-Control", "X-Requested-With"}
	r.Use(cors.New(config))

	// 中间件
	r.Use(middleware.Logger())
	r.Use(middleware.Recovery())

	// Swagger 文档
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// 初始化处理器
	authHandler := handler.NewAuthHandler()
	userHandler := handler.NewUserHandler()
	
	// 初始化客户管理相关组件
	customerRepo := repository.NewCustomerRepository(database.GetDB())
	customerService := service.NewCustomerService(customerRepo)
	customerHandler := handler.NewCustomerHandler(customerService)

	// 初始化项目管理相关组件
	projectRepo := repository.NewProjectRepository(database.GetDB())
	projectService := service.NewProjectService(projectRepo, customerRepo)
	projectHandler := handler.NewProjectHandler(projectService)

	// 初始化子项管理相关组件
	lineItemRepo := repository.NewLineItemRepository(database.GetDB())
	lineItemService := service.NewLineItemService(lineItemRepo, projectRepo)
	lineItemHandler := handler.NewLineItemHandler(lineItemService)

	// 初始化报价管理相关组件
	quoteRepo := repository.NewQuoteRepository(database.GetDB())
	quoteService := service.NewQuoteService(quoteRepo, projectRepo)
	quoteHandler := handler.NewQuoteHandler(quoteService)

	// 初始化发票管理相关组件
	invoiceRepo := repository.NewInvoiceRepository(database.GetDB())
	incomeRepo := repository.NewIncomeRepository(database.GetDB())
	invoiceService := service.NewInvoiceService(invoiceRepo, quoteRepo, incomeRepo)
	invoiceHandler := handler.NewInvoiceHandler(invoiceService)

	// 初始化收入管理相关组件
	incomeService := service.NewIncomeService(incomeRepo, invoiceRepo)
	incomeHandler := handler.NewIncomeHandler(incomeService)

	// 初始化支出管理相关组件
	expenseRepo := repository.NewExpenseRepository(database.GetDB())
	expenseService := service.NewExpenseService(expenseRepo, projectRepo)
	expenseHandler := handler.NewExpenseHandler(expenseService)

	// API 路由组
	v1 := r.Group("/api/v1")
	{
		// 公开路由（无需认证）
		setupPublicRoutes(v1)
		
		// 认证相关路由
		setupAuthRoutes(v1, authHandler)
		
		// 需要认证的路由
		setupProtectedRoutes(v1, authHandler, userHandler, customerHandler, projectHandler, lineItemHandler, quoteHandler, invoiceHandler, incomeHandler, expenseHandler)
	}

	return r
}

// setupPublicRoutes 设置公开路由
func setupPublicRoutes(rg *gin.RouterGroup) {
	public := rg.Group("")
	{
		// 健康检查
		public.GET("/health", handler.HealthCheck)
		
		// 示例路由
		public.GET("/ping", handler.Ping)
		
		// CORS 测试端点
		public.GET("/cors-test", func(c *gin.Context) {
			c.JSON(200, gin.H{
				"message": "CORS is working",
				"origin":  c.Request.Header.Get("Origin"),
			})
		})
	}
}

// setupAuthRoutes 设置认证相关路由
func setupAuthRoutes(rg *gin.RouterGroup, authHandler *handler.AuthHandler) {
	auth := rg.Group("/auth")
	{
		auth.POST("/login", authHandler.Login)
	}
}

// setupProtectedRoutes 设置需要认证的路由
func setupProtectedRoutes(rg *gin.RouterGroup, authHandler *handler.AuthHandler, userHandler *handler.UserHandler, customerHandler *handler.CustomerHandler, projectHandler *handler.ProjectHandler, lineItemHandler *handler.LineItemHandler, quoteHandler *handler.QuoteHandler, invoiceHandler *handler.InvoiceHandler, incomeHandler *handler.IncomeHandler, expenseHandler *handler.ExpenseHandler) {
	protected := rg.Group("")
	protected.Use(middleware.AuthMiddleware())
	{
		// 用户认证信息
		protected.GET("/auth/profile", authHandler.GetProfile)
		
		// 用户管理路由
		setupUserRoutes(protected, userHandler)
		
		// 客户管理路由
		setupCustomerRoutes(protected, customerHandler, projectHandler)
		
		// 项目管理路由
		setupProjectRoutes(protected, projectHandler)
		
		// 子项管理路由
		setupLineItemRoutes(protected, lineItemHandler)
		
		// 报价管理路由
		setupQuoteRoutes(protected, quoteHandler)
		
		// 发票管理路由
		setupInvoiceRoutes(protected, invoiceHandler)
		
		// 收入管理路由
		setupIncomeRoutes(protected, incomeHandler)
		
		// 支出管理路由
		setupExpenseRoutes(protected, expenseHandler)
	}
}

// setupUserRoutes 设置用户管理路由
func setupUserRoutes(rg *gin.RouterGroup, userHandler *handler.UserHandler) {
	users := rg.Group("/users")
	{
		// 用户列表和创建
		users.GET("", userHandler.GetUsers)      // 获取用户列表
		users.POST("", userHandler.CreateUser)   // 创建用户
		
		// 用户搜索和统计
		users.GET("/search", userHandler.SearchUsers) // 搜索用户
		users.GET("/stats", userHandler.GetUserStats) // 用户统计
		
		// 单个用户操作
		users.GET("/:id", userHandler.GetUser)       // 获取用户详情
		users.PUT("/:id", userHandler.UpdateUser)    // 更新用户
		users.DELETE("/:id", userHandler.DeleteUser) // 删除用户
		
		// 用户状态管理
		users.PUT("/:id/password", userHandler.ChangePassword)     // 修改密码
		users.PUT("/:id/activate", userHandler.ActivateUser)       // 激活用户
		users.PUT("/:id/deactivate", userHandler.DeactivateUser)   // 停用用户
	}
}

// setupCustomerRoutes 设置客户管理路由
func setupCustomerRoutes(rg *gin.RouterGroup, customerHandler *handler.CustomerHandler, projectHandler *handler.ProjectHandler) {
	customers := rg.Group("/customers")
	{
		// 客户列表和创建
		customers.GET("", customerHandler.GetCustomers)      // 获取客户列表
		customers.POST("", customerHandler.CreateCustomer)   // 创建客户
		
		// 客户搜索和统计
		customers.GET("/search", customerHandler.SearchCustomers) // 搜索客户
		customers.GET("/stats", customerHandler.GetCustomerStats) // 客户统计
		
		// 单个客户操作
		customers.GET("/:id", customerHandler.GetCustomer)       // 获取客户详情
		customers.PUT("/:id", customerHandler.UpdateCustomer)    // 更新客户
		customers.DELETE("/:id", customerHandler.DeleteCustomer) // 删除客户
		
		// 客户相关的项目路由
		customers.GET("/:id/projects", projectHandler.GetProjectsByCustomer) // 获取客户的项目列表
	}
}

// setupProjectRoutes 设置项目管理路由
func setupProjectRoutes(rg *gin.RouterGroup, projectHandler *handler.ProjectHandler) {
	projects := rg.Group("/projects")
	{
		// 项目列表和创建
		projects.GET("", projectHandler.GetProjects)      // 获取项目列表
		projects.POST("", projectHandler.CreateProject)   // 创建项目
		
		// 项目搜索和统计
		projects.GET("/search", projectHandler.SearchProjects) // 搜索项目
		projects.GET("/stats", projectHandler.GetProjectStats) // 项目统计
		
		// 单个项目操作
		projects.GET("/:id", projectHandler.GetProject)       // 获取项目详情
		projects.PUT("/:id", projectHandler.UpdateProject)    // 更新项目
		projects.DELETE("/:id", projectHandler.DeleteProject) // 删除项目
	}
	
	// 客户相关的项目路由 - 添加到现有的customers路由组中
	// 这个路由会在setupCustomerRoutes中处理，避免路由冲突
}

// setupLineItemRoutes 设置子项管理路由
func setupLineItemRoutes(rg *gin.RouterGroup, lineItemHandler *handler.LineItemHandler) {
	lineItems := rg.Group("/line-items")
	{
		// 子项列表和创建
		lineItems.GET("", lineItemHandler.GetLineItems)      // 获取子项列表
		lineItems.POST("", lineItemHandler.CreateLineItem)   // 创建子项
		
		// 子项搜索
		lineItems.GET("/search", lineItemHandler.SearchLineItems) // 搜索子项
		
		// 单个子项操作
		lineItems.GET("/:id", lineItemHandler.GetLineItem)       // 获取子项详情
		lineItems.PUT("/:id", lineItemHandler.UpdateLineItem)    // 更新子项
		lineItems.DELETE("/:id", lineItemHandler.DeleteLineItem) // 删除子项
	}
	
	// 项目相关的子项路由 - 使用与项目路由一致的参数名
	projects := rg.Group("/projects")
	{
		projects.GET("/:id/line-items", lineItemHandler.GetLineItemsByProject) // 获取项目的子项列表
	}
}

// setupQuoteRoutes 设置报价管理路由
func setupQuoteRoutes(rg *gin.RouterGroup, quoteHandler *handler.QuoteHandler) {
	quotes := rg.Group("/quotes")
	{
		// 报价列表和创建
		quotes.GET("", quoteHandler.GetQuotes)      // 获取报价列表
		quotes.POST("", quoteHandler.CreateQuote)   // 创建报价
		
		// 报价搜索和统计
		quotes.POST("/search", quoteHandler.SearchQuotes) // 搜索报价
		quotes.GET("/stats", quoteHandler.GetQuoteStats)  // 报价统计
		
		// 根据编号获取报价
		quotes.GET("/number/:quote_number", quoteHandler.GetQuoteByNumber) // 根据编号获取报价
		
		// 单个报价操作
		quotes.GET("/:id", quoteHandler.GetQuote)       // 获取报价详情
		quotes.PUT("/:id", quoteHandler.UpdateQuote)    // 更新报价
		quotes.DELETE("/:id", quoteHandler.DeleteQuote) // 删除报价
		
		// 报价状态和计算
		quotes.PUT("/:id/status", quoteHandler.UpdateQuoteStatus)      // 更新报价状态
		quotes.POST("/:id/recalculate", quoteHandler.RecalculateQuoteTotals) // 重新计算总额
	}
	
	// 项目相关的报价路由
	projects := rg.Group("/projects")
	{
		projects.GET("/:id/quotes", quoteHandler.GetQuotesByProject) // 获取项目的报价列表
	}
}

// setupInvoiceRoutes 设置发票管理路由
func setupInvoiceRoutes(rg *gin.RouterGroup, invoiceHandler *handler.InvoiceHandler) {
	invoices := rg.Group("/invoices")
	{
		// 发票列表和创建
		invoices.GET("", invoiceHandler.GetInvoices)      // 获取发票列表
		invoices.POST("", invoiceHandler.CreateInvoice)   // 创建发票
		
		// 发票搜索和统计
		invoices.POST("/search", invoiceHandler.SearchInvoices) // 搜索发票
		invoices.GET("/stats", invoiceHandler.GetInvoiceStats)  // 发票统计
		
		// 根据编号获取发票
		invoices.GET("/number/:invoice_number", invoiceHandler.GetInvoiceByNumber) // 根据编号获取发票
		
		// 单个发票操作
		invoices.GET("/:id", invoiceHandler.GetInvoice)       // 获取发票详情
		invoices.PUT("/:id", invoiceHandler.UpdateInvoice)    // 更新发票
		invoices.DELETE("/:id", invoiceHandler.DeleteInvoice) // 删除发票
		
		// 发票状态和计算
		invoices.PUT("/:id/status", invoiceHandler.UpdateInvoiceStatus)      // 更新发票状态
		invoices.POST("/:id/recalculate", invoiceHandler.RecalculatePaidAmount) // 重新计算支付金额
		
		// 系统操作
		invoices.POST("/update-overdue", invoiceHandler.UpdateOverdueInvoices) // 更新逾期状态
	}
	
	// 报价相关的发票路由
	quotes := rg.Group("/quotes")
	{
		quotes.GET("/:id/invoices", invoiceHandler.GetInvoicesByQuote)           // 获取报价的发票列表
		quotes.POST("/:id/create-invoice", invoiceHandler.CreateInvoiceFromQuote) // 从报价创建发票
	}
}

// setupIncomeRoutes 设置收入管理路由
func setupIncomeRoutes(rg *gin.RouterGroup, incomeHandler *handler.IncomeHandler) {
	incomes := rg.Group("/incomes")
	{
		// 收入记录列表和创建
		incomes.GET("", incomeHandler.GetIncomes)      // 获取收入记录列表
		incomes.POST("", incomeHandler.CreateIncome)   // 创建收入记录
		
		// 收入记录搜索和统计
		incomes.POST("/search", incomeHandler.SearchIncomes) // 搜索收入记录
		incomes.GET("/stats", incomeHandler.GetIncomeStats)  // 收入统计
		incomes.GET("/monthly-stats", incomeHandler.GetMonthlyStats) // 月度统计
		
		// 单个收入记录操作
		incomes.GET("/:id", incomeHandler.GetIncome)       // 获取收入记录详情
		incomes.PUT("/:id", incomeHandler.UpdateIncome)    // 更新收入记录
		incomes.DELETE("/:id", incomeHandler.DeleteIncome) // 删除收入记录
	}
	
	// 发票相关的收入记录路由
	invoices := rg.Group("/invoices")
	{
		invoices.GET("/:id/incomes", incomeHandler.GetIncomesByInvoice) // 获取发票的收入记录列表
	}
}

// setupExpenseRoutes 设置支出管理路由
func setupExpenseRoutes(rg *gin.RouterGroup, expenseHandler *handler.ExpenseHandler) {
	expenses := rg.Group("/expenses")
	{
		// 支出记录列表和创建
		expenses.GET("", expenseHandler.GetExpenses)      // 获取支出记录列表
		expenses.POST("", expenseHandler.CreateExpense)   // 创建支出记录
		
		// 支出记录搜索和统计
		expenses.POST("/search", expenseHandler.SearchExpenses) // 搜索支出记录
		expenses.GET("/stats", expenseHandler.GetExpenseStats)  // 支出统计
		expenses.GET("/monthly-stats", expenseHandler.GetMonthlyStats) // 月度统计
		expenses.GET("/category-stats", expenseHandler.GetCategoryStats) // 类别统计
		expenses.GET("/supplier-stats", expenseHandler.GetSupplierStats) // 供应商统计
		expenses.GET("/project-stats", expenseHandler.GetProjectExpenseStats) // 项目支出统计
		
		// 单个支出记录操作
		expenses.GET("/:id", expenseHandler.GetExpense)       // 获取支出记录详情
		expenses.PUT("/:id", expenseHandler.UpdateExpense)    // 更新支出记录
		expenses.DELETE("/:id", expenseHandler.DeleteExpense) // 删除支出记录
	}
	
	// 项目相关的支出记录路由
	projects := rg.Group("/projects")
	{
		projects.GET("/:id/expenses", expenseHandler.GetExpensesByProject) // 获取项目的支出记录列表
	}
}
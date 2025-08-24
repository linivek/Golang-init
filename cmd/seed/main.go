package main

import (
	"backend-app/config"
	"backend-app/internal/model"
	"backend-app/internal/repository"
	"backend-app/internal/service"
	"backend-app/pkg/database"
	"backend-app/pkg/logger"
	"fmt"
	"log"
	"time"

	"github.com/joho/godotenv"
)

func main() {
	// 加载环境变量
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	// 加载配置
	if err := config.LoadConfig(); err != nil {
		log.Fatal("Failed to load config:", err)
	}

	// 初始化日志
	logger.Init("info", "json")

	// 初始化数据库
	if err := database.InitDatabase(); err != nil {
		log.Fatal("Failed to initialize database:", err)
	}

	// 自动迁移数据库表结构
	if err := database.AutoMigrate(); err != nil {
		log.Fatal("Failed to migrate database:", err)
	}

	// 创建用户服务
	userService := service.NewUserService()

	// 创建客户服务
	customerRepo := repository.NewCustomerRepository(database.GetDB())
	customerService := service.NewCustomerService(customerRepo)

	// 检查是否已存在管理员用户
	if _, err := userService.GetUserByUsername("admin"); err == nil {
		logger.Info("Admin user already exists, skipping user seed")
	} else {
		// 创建用户数据
		createUsers(userService)
	}

	// 创建客户数据
	createCustomers(customerService)

	// 创建项目数据
	projectRepo := repository.NewProjectRepository(database.GetDB())
	projectService := service.NewProjectService(projectRepo, customerRepo)
	createProjects(projectService)

	// 创建子项数据
	lineItemRepo := repository.NewLineItemRepository(database.GetDB())
	lineItemService := service.NewLineItemService(lineItemRepo, projectRepo)
	createLineItems(lineItemService)

	logger.Info("Database seeding completed")
}

// createUsers 创建用户数据
func createUsers(userService *service.UserService) {
	// 创建默认管理员用户
	adminUser := model.CreateUserRequest{
		Username:  "admin",
		Email:     "admin@handyman.com",
		Password:  "admin123",
		Role:      model.UserRoleAdmin,
		FirstName: "System",
		LastName:  "Administrator",
	}

	user, err := userService.CreateUser(adminUser)
	if err != nil {
		log.Fatal("Failed to create admin user:", err)
	}

	logger.Info("Default admin user created successfully")
	logger.Info("Username: admin")
	logger.Info("Password: admin123")
	logger.Info("Email: admin@handyman.com")
	logger.Info("User ID: " + fmt.Sprintf("%d", user.ID))

	// 创建测试用户
	testUser := model.CreateUserRequest{
		Username:  "testuser",
		Email:     "test@handyman.com",
		Password:  "test123",
		Role:      model.UserRoleUser,
		FirstName: "Test",
		LastName:  "User",
	}

	testUserCreated, err := userService.CreateUser(testUser)
	if err != nil {
		log.Printf("Failed to create test user: %v", err)
	} else {
		logger.Info("Test user created successfully")
		logger.Info("Username: testuser")
		logger.Info("Password: test123")
		logger.Info("Email: test@handyman.com")
		logger.Info("User ID: " + fmt.Sprintf("%d", testUserCreated.ID))
	}
}

// createCustomers 创建客户数据
func createCustomers(customerService service.CustomerService) {
	logger.Info("Creating sample customers...")

	customers := []model.CustomerCreateRequest{
		{
			Name:    "张三",
			Phone:   "13800138001",
			Email:   "zhangsan@example.com",
			Address: "北京市朝阳区建国门外大街1号",
			Notes:   "VIP客户，优先处理",
		},
		{
			Name:    "李四",
			Phone:   "13800138002",
			Email:   "lisi@example.com",
			Address: "上海市浦东新区陆家嘴环路1000号",
			Notes:   "老客户，信誉良好",
		},
		{
			Name:    "王五",
			Phone:   "13800138003",
			Email:   "wangwu@example.com",
			Address: "广州市天河区珠江新城花城大道85号",
			Notes:   "",
		},
		{
			Name:    "赵六",
			Phone:   "13800138004",
			Email:   "zhaoliu@example.com",
			Address: "深圳市南山区科技园南区高新南一道6号",
			Notes:   "新客户，需要特别关注",
		},
		{
			Name:    "钱七",
			Phone:   "13800138005",
			Email:   "qianqi@example.com",
			Address: "杭州市西湖区文三路90号",
			Notes:   "企业客户，批量业务",
		},
		{
			Name:    "孙八",
			Phone:   "",
			Email:   "sunba@example.com",
			Address: "成都市高新区天府大道中段1366号",
			Notes:   "只有邮箱联系方式",
		},
		{
			Name:    "周九",
			Phone:   "13800138007",
			Email:   "",
			Address: "",
			Notes:   "只有电话联系方式",
		},
		{
			Name:    "吴十",
			Phone:   "13800138008",
			Email:   "wushi@example.com",
			Address: "武汉市江汉区中山大道818号",
			Notes:   "定期维护客户",
		},
	}

	for i, customerReq := range customers {
		customer, err := customerService.CreateCustomer(&customerReq)
		if err != nil {
			logger.Error(fmt.Sprintf("Failed to create customer %s: %v", customerReq.Name, err))
			continue
		}
		logger.Info(fmt.Sprintf("Customer %d created: %s (ID: %d)", i+1, customer.Name, customer.ID))
	}

	logger.Info("Sample customers created successfully")
}

// createProjects 创建项目数据
func createProjects(projectService service.ProjectService) {
	logger.Info("Creating sample projects...")

	// 解析时间
	parseTime := func(timeStr string) *time.Time {
		t, err := time.Parse("2006-01-02", timeStr)
		if err != nil {
			return nil
		}
		return &t
	}

	projects := []model.ProjectCreateRequest{
		{
			CustomerID:  1, // 张三
			Name:        "厨房装修项目",
			Description: "包括橱柜安装、瓷砖铺设、水电改造等工程",
			StartDate:   parseTime("2024-01-15"),
			EndDate:     parseTime("2024-02-15"),
			Status:      model.ProjectStatusOngoing,
		},
		{
			CustomerID:  1, // 张三
			Name:        "卫生间翻新",
			Description: "卫生间防水、瓷砖更换、洁具安装",
			StartDate:   parseTime("2024-03-01"),
			EndDate:     parseTime("2024-03-20"),
			Status:      model.ProjectStatusPending,
		},
		{
			CustomerID:  2, // 李四
			Name:        "客厅吊顶工程",
			Description: "客厅石膏板吊顶、LED灯带安装",
			StartDate:   parseTime("2023-12-01"),
			EndDate:     parseTime("2023-12-15"),
			Status:      model.ProjectStatusCompleted,
		},
		{
			CustomerID:  2, // 李四
			Name:        "阳台封装项目",
			Description: "阳台玻璃封装、防水处理",
			StartDate:   parseTime("2024-02-01"),
			EndDate:     parseTime("2024-02-10"),
			Status:      model.ProjectStatusOngoing,
		},
		{
			CustomerID:  3, // 王五
			Name:        "全屋地板安装",
			Description: "客厅、卧室实木地板铺设",
			StartDate:   parseTime("2024-01-20"),
			EndDate:     parseTime("2024-02-05"),
			Status:      model.ProjectStatusOngoing,
		},
		{
			CustomerID:  4, // 赵六
			Name:        "办公室装修",
			Description: "办公室隔断、地毯、照明系统安装",
			StartDate:   parseTime("2024-03-15"),
			EndDate:     parseTime("2024-04-30"),
			Status:      model.ProjectStatusPending,
		},
		{
			CustomerID:  5, // 钱七
			Name:        "商铺门面改造",
			Description: "店面门头设计、内部装修",
			StartDate:   parseTime("2024-01-10"),
			EndDate:     parseTime("2024-01-25"),
			Status:      model.ProjectStatusCompleted,
		},
		{
			CustomerID:  5, // 钱七
			Name:        "仓库整理项目",
			Description: "仓库货架安装、地面处理",
			StartDate:   parseTime("2024-02-20"),
			EndDate:     parseTime("2024-03-05"),
			Status:      model.ProjectStatusOngoing,
		},
		{
			CustomerID:  6, // 孙八
			Name:        "花园景观设计",
			Description: "庭院绿化、水景安装",
			StartDate:   parseTime("2024-04-01"),
			EndDate:     parseTime("2024-05-15"),
			Status:      model.ProjectStatusPending,
		},
		{
			CustomerID:  8, // 吴十
			Name:        "设备维护项目",
			Description: "定期设备检查和维护",
			StartDate:   parseTime("2024-01-01"),
			EndDate:     parseTime("2024-12-31"),
			Status:      model.ProjectStatusOngoing,
		},
	}

	for i, projectReq := range projects {
		project, err := projectService.CreateProject(&projectReq)
		if err != nil {
			logger.Error(fmt.Sprintf("Failed to create project %s: %v", projectReq.Name, err))
			continue
		}
		logger.Info(fmt.Sprintf("Project %d created: %s (ID: %d, Customer: %s)", 
			i+1, project.Name, project.ID, project.Customer.Name))
	}

	logger.Info("Sample projects created successfully")
}

// createLineItems 创建子项数据
func createLineItems(lineItemService service.LineItemService) {
	logger.Info("Creating sample line items...")

	lineItems := []model.LineItemCreateRequest{
		// 项目1: 厨房装修项目
		{
			ProjectID:   1,
			Description: "橱柜安装",
			Category:    model.LineItemCategoryMaterial,
			Quantity:    1,
			UnitPrice:   3500.00,
			Notes:       "定制实木橱柜，包含上下柜",
		},
		{
			ProjectID:   1,
			Description: "瓷砖铺设",
			Category:    model.LineItemCategoryLabor,
			Quantity:    15,
			UnitPrice:   80.00,
			Notes:       "厨房地面和墙面瓷砖铺设",
		},
		{
			ProjectID:   1,
			Description: "水电改造",
			Category:    model.LineItemCategoryLabor,
			Quantity:    1,
			UnitPrice:   1200.00,
			Notes:       "厨房水电线路重新布置",
		},
		
		// 项目2: 卫生间翻新
		{
			ProjectID:   2,
			Description: "防水处理",
			Category:    model.LineItemCategoryLabor,
			Quantity:    1,
			UnitPrice:   800.00,
			Notes:       "卫生间防水涂料施工",
		},
		{
			ProjectID:   2,
			Description: "洁具安装",
			Category:    model.LineItemCategoryMaterial,
			Quantity:    1,
			UnitPrice:   2200.00,
			Notes:       "马桶、洗手盆、花洒套装",
		},
		
		// 项目3: 客厅吊顶工程
		{
			ProjectID:   3,
			Description: "石膏板吊顶",
			Category:    model.LineItemCategoryMaterial,
			Quantity:    25,
			UnitPrice:   45.00,
			Notes:       "客厅石膏板吊顶材料",
		},
		{
			ProjectID:   3,
			Description: "LED灯带安装",
			Category:    model.LineItemCategoryLabor,
			Quantity:    1,
			UnitPrice:   600.00,
			Notes:       "LED灯带及控制器安装",
		},
		
		// 项目4: 阳台封装项目
		{
			ProjectID:   4,
			Description: "玻璃窗安装",
			Category:    model.LineItemCategoryMaterial,
			Quantity:    6,
			UnitPrice:   350.00,
			Notes:       "双层中空玻璃窗",
		},
		{
			ProjectID:   4,
			Description: "防水处理",
			Category:    model.LineItemCategoryLabor,
			Quantity:    1,
			UnitPrice:   500.00,
			Notes:       "阳台防水涂料施工",
		},
		
		// 项目5: 全屋地板安装
		{
			ProjectID:   5,
			Description: "实木地板",
			Category:    model.LineItemCategoryMaterial,
			Quantity:    80,
			UnitPrice:   120.00,
			Notes:       "优质实木地板，包含踢脚线",
		},
		{
			ProjectID:   5,
			Description: "地板安装人工",
			Category:    model.LineItemCategoryLabor,
			Quantity:    80,
			UnitPrice:   25.00,
			Notes:       "专业地板安装服务",
		},
		
		// 项目6: 办公室装修
		{
			ProjectID:   6,
			Description: "办公隔断",
			Category:    model.LineItemCategoryMaterial,
			Quantity:    10,
			UnitPrice:   450.00,
			Notes:       "玻璃隔断墙系统",
		},
		{
			ProjectID:   6,
			Description: "地毯铺设",
			Category:    model.LineItemCategoryMaterial,
			Quantity:    100,
			UnitPrice:   35.00,
			Notes:       "办公室地毯，防静电",
		},
		{
			ProjectID:   6,
			Description: "照明系统",
			Category:    model.LineItemCategoryOther,
			Quantity:    1,
			UnitPrice:   2800.00,
			Notes:       "LED办公照明系统安装",
		},
		
		// 项目7: 商铺门面改造
		{
			ProjectID:   7,
			Description: "门头设计制作",
			Category:    model.LineItemCategoryMaterial,
			Quantity:    1,
			UnitPrice:   3200.00,
			Notes:       "LED发光字门头招牌",
		},
		{
			ProjectID:   7,
			Description: "内部装修",
			Category:    model.LineItemCategoryLabor,
			Quantity:    1,
			UnitPrice:   4500.00,
			Notes:       "店面内部装修施工",
		},
	}

	for i, lineItemReq := range lineItems {
		lineItem, err := lineItemService.CreateLineItem(&lineItemReq)
		if err != nil {
			logger.Error(fmt.Sprintf("Failed to create line item %s: %v", lineItemReq.Description, err))
			continue
		}
		logger.Info(fmt.Sprintf("Line item %d created: %s (ID: %d, Project ID: %d)", 
			i+1, lineItem.Description, lineItem.ID, lineItem.ProjectID))
	}

	logger.Info("Sample line items created successfully")
}
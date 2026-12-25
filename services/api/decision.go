package main

// Decision engine: turns a brand's own numbers into ranked, brand-specific
// decisions. Every projection is a range with explicit assumptions derived
// from the brand's inputs — no invented market numbers.

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
)

type ChannelInput struct {
	Name       string  `json:"name"`
	SpendEGP   float64 `json:"spend_egp"`
	Messages   int64   `json:"messages"`
	Bookings   int64   `json:"bookings"`
	Sales      int64   `json:"sales"`
	RevenueEGP float64 `json:"revenue_egp"`
}
type CompetitorInput struct {
	Name   string  `json:"name"`
	Price  float64 `json:"price_egp"`
	Rating float64 `json:"rating"`
	Area   string  `json:"area"`
}
type ComplaintInput struct {
	Topic string `json:"topic"`
	Count int64  `json:"count"`
}

type BrandInput struct {
	BrandName        string            `json:"brand_name"`
	Sector           string            `json:"sector"`
	Area             string            `json:"area"`
	MainOffer        string            `json:"main_offer"`
	PriceEGP         float64           `json:"price_egp"`
	MarginPct        float64           `json:"margin_pct"`
	MonthlyBudgetEGP float64           `json:"monthly_budget_egp"`
	Rating           float64           `json:"rating"`
	ReviewsCount     int64             `json:"reviews_count"`
	MessagesMonth    int64             `json:"messages_month"`
	BookingsMonth    int64             `json:"bookings_month"`
	SalesMonth       int64             `json:"sales_month"`
	RevenueMonthEGP  float64           `json:"revenue_month_egp"`
	NoShowPct        float64           `json:"no_show_pct"`
	ReplyMinutes     float64           `json:"reply_minutes"`
	DormantCustomers int64             `json:"dormant_customers"`
	Channels         []ChannelInput    `json:"channels"`
	Competitors      []CompetitorInput `json:"competitors"`
	Complaints       []ComplaintInput  `json:"complaints"`
}

type Range struct {
	Low  float64 `json:"low"`
	Mid  float64 `json:"mid"`
	High float64 `json:"high"`
}
type Task struct {
	Title   string `json:"title"`
	Owner   string `json:"owner"`
	DueDays int    `json:"due_days"`
	Measure string `json:"measure"`
}
type Decision struct {
	ID             string   `json:"id"`
	Type           string   `json:"type"`
	Title          string   `json:"title"`
	Do             string   `json:"do"`
	Dont           string   `json:"dont"`
	Why            string   `json:"why"`
	Evidence       []string `json:"evidence"`
	CostEGP        float64  `json:"cost_egp"`
	ExpectedProfit Range    `json:"expected_profit_egp"`
	ExpectedSales  Range    `json:"expected_sales"`
	Assumptions    []string `json:"assumptions"`
	Risk           string   `json:"risk"`
	Confidence     string   `json:"confidence"`
	ImpactScore    float64  `json:"impact_score"`
	Tasks          []Task   `json:"tasks"`
}
type DecisionReport struct {
	Brand      string         `json:"brand"`
	Headline   string         `json:"headline"`
	Top        *Decision      `json:"top_decision"`
	Decisions  []Decision     `json:"decisions"`
	Metrics    map[string]any `json:"metrics"`
	Visuals    map[string]any `json:"visuals"`
	Disclaimer string         `json:"disclaimer"`
}

func r0(v float64) float64 { return math.Round(v) }
func rng(low, mid, high float64) Range {
	return Range{r0(low), r0(mid), r0(high)}
}
func pct(part, whole float64) float64 {
	if whole <= 0 {
		return 0
	}
	return math.Round(1000*part/whole) / 10
}

func validateBrand(in BrandInput) error {
	if strings.TrimSpace(in.BrandName) == "" || in.PriceEGP <= 0 {
		return fmt.Errorf("اسم البراند وسعر العرض الأساسي مطلوبين عشان القرار يبقى مبني على أرقامك")
	}
	if in.MarginPct <= 0 || in.MarginPct > 95 {
		return fmt.Errorf("هامش الربح لازم يكون نسبة بين ١ و٩٥٪")
	}
	if in.MessagesMonth < 0 || in.BookingsMonth < 0 || in.SalesMonth < 0 {
		return fmt.Errorf("أرقام الرسائل والحجوزات والمبيعات ما ينفعش تكون سالبة")
	}
	return nil
}

func buildDecisionReport(in BrandInput) DecisionReport {
	marginPerSale := in.PriceEGP * in.MarginPct / 100
	msgToBooking := pct(float64(in.BookingsMonth), float64(in.MessagesMonth))
	bookingToSale := pct(float64(in.SalesMonth), float64(in.BookingsMonth))
	msgToSale := pct(float64(in.SalesMonth), float64(in.MessagesMonth))
	avgTicket := in.PriceEGP
	if in.SalesMonth > 0 && in.RevenueMonthEGP > 0 {
		avgTicket = in.RevenueMonthEGP / float64(in.SalesMonth)
	}
	// Value of one message at current funnel performance.
	profitPerMessage := 0.0
	if in.MessagesMonth > 0 {
		profitPerMessage = float64(in.SalesMonth) * marginPerSale / float64(in.MessagesMonth)
	}
	maxCPL := profitPerMessage // paying more per message than this loses money

	var decisions []Decision
	add := func(d Decision) {
		d.ImpactScore = r0(d.ExpectedProfit.Mid - d.CostEGP)
		decisions = append(decisions, d)
	}

	// Channel economics.
	type chStat struct {
		ChannelInput
		CPL, Profit, ROAS float64
	}
	var chs []chStat
	var totalSpend float64
	for _, c := range in.Channels {
		st := chStat{ChannelInput: c}
		if c.Messages > 0 {
			st.CPL = c.SpendEGP / float64(c.Messages)
		}
		st.Profit = float64(c.Sales)*marginPerSale - c.SpendEGP
		if c.SpendEGP > 0 {
			st.ROAS = c.RevenueEGP / c.SpendEGP
		}
		chs = append(chs, st)
		totalSpend += c.SpendEGP
	}
	sort.Slice(chs, func(i, j int) bool { return chs[i].CPL < chs[j].CPL })

	// 1) Stop waste: worst channel losing money.
	if len(chs) > 0 {
		worst := chs[0]
		for _, c := range chs {
			if c.Profit < worst.Profit {
				worst = c
			}
		}
		if worst.SpendEGP > 0 && worst.Profit < 0 {
			saved := -worst.Profit
			add(Decision{
				ID: "stop-waste", Type: "إيقاف هدر",
				Title: fmt.Sprintf("أوقف قناة %s فورًا — بتخسرك %s ج شهريًا", worst.Name, num(saved)),
				Do:    fmt.Sprintf("أوقف صرف %s النهاردة، وحوّل ميزانيتها (%s ج) للقناة الأرخص أو لإعادة تنشيط عملائك القدام.", worst.Name, num(worst.SpendEGP)),
				Dont:  "ما تزودش ميزانيتها على أمل إنها تتحسن، وما تحكمش عليها بعدد الرسائل.",
				Why:   fmt.Sprintf("القناة جابت %d رسالة و%d عملية بيع بس. ربح مبيعاتها %s ج وصرفها %s ج، يعني صافي خسارة %s ج كل شهر.", worst.Messages, worst.Sales, num(float64(worst.Sales)*marginPerSale), num(worst.SpendEGP), num(saved)),
				Evidence: []string{
					fmt.Sprintf("تكلفة الرسالة في %s = %s ج، وأقصى تكلفة رسالة تكسبك عند هامشك الحالي = %s ج", worst.Name, num(worst.CPL), num(maxCPL)),
					fmt.Sprintf("هامش ربح العملية الواحدة عندك = %s ج (سعر %s × هامش %.0f٪)", num(marginPerSale), num(in.PriceEGP), in.MarginPct),
				},
				CostEGP: 0, ExpectedProfit: rng(saved*0.8, saved, saved),
				ExpectedSales: Range{0, 0, 0},
				Assumptions:   []string{"نفس أرقام الشهر اللي دخلتها تتكرر لو كملت الصرف", "إيقاف القناة لا يقلل مبيعات القنوات التانية"},
				Risk:          "لو القناة بتجيب عملاء بيشتروا بعد أكتر من شهر، الخسارة الحقيقية أقل — عشان كده بنقيس ٣٠ يوم بعد الإيقاف.",
				Confidence:    "عالية — مبنية على أرقامك المباشرة",
				Tasks: []Task{
					{"أوقف حملات القناة الخاسرة", "صاحب النشاط", 0, "الصرف يبقى صفر من بكرة"},
					{"حوّل الميزانية المحررة للقناة الأرخص", "صاحب النشاط", 1, "تكلفة الرسالة الكلية تنزل"},
					{"قارن المبيعات بعد ٣٠ يوم", "Growth OS", 30, "المبيعات ما تنزلش أكتر من مبيعات القناة الموقوفة"},
				},
			})
		}
		// Channel shift when best is much cheaper and profitable.
		if len(chs) > 1 {
			best, worst := chs[0], chs[len(chs)-1]
			if best.CPL > 0 && worst.CPL > best.CPL*1.8 && best.Profit > 0 {
				shift := worst.SpendEGP * 0.5
				extraMsgs := shift / best.CPL
				extraSales := extraMsgs * msgToSale / 100
				profit := extraSales * marginPerSale
				add(Decision{
					ID: "channel-shift", Type: "قناة إعلان",
					Title: fmt.Sprintf("انقل نص ميزانية %s إلى %s", worst.Name, best.Name),
					Do:    fmt.Sprintf("حوّل %s ج شهريًا من %s إلى %s لمدة ١٤ يوم اختبار، بنفس العرض والرسالة.", num(shift), worst.Name, best.Name),
					Dont:  "ما تنقلش الميزانية كلها مرة واحدة قبل ما تتأكد إن القناة الأرخص بتستوعب صرف أكبر بنفس التكلفة.",
					Why:   fmt.Sprintf("رسالة %s بتكلفك %s ج ورسالة %s بتكلفك %s ج — نفس الفلوس تجيب رسائل أكتر بكتير من القناة الأرخص.", best.Name, num(best.CPL), worst.Name, num(worst.CPL)),
					Evidence: []string{
						fmt.Sprintf("نسبة تحويل رسائلك لبيع حاليًا %.1f٪، فكل %s رسالة إضافية ≈ %.1f عملية بيع", msgToSale, num(extraMsgs), extraSales),
					},
					CostEGP: 0, ExpectedProfit: rng(profit*0.4, profit*0.7, profit),
					ExpectedSales: rng(extraSales*0.4, extraSales*0.7, extraSales),
					Assumptions:   []string{"تكلفة رسالة القناة الأرخص تفضل قريبة مع زيادة الصرف (عشان كده المدى واسع)", "نسبة تحويل الرسائل لبيع تفضل زي ما هي"},
					Risk:          "تشبع الجمهور في القناة الأرخص يرفع التكلفة — الاختبار ١٤ يوم بسقف واضح.",
					Confidence:    "متوسطة",
					Tasks: []Task{
						{"حوّل نص الميزانية وراقب تكلفة الرسالة يوميًا", "صاحب النشاط", 1, "تكلفة الرسالة ما تزيدش أكتر من ٣٠٪"},
						{"احسم بعد ١٤ يوم: أكمل ولا أرجع", "Growth OS", 14, "قرار مبني على تكلفة البيع مش الرسالة"},
					},
				})
			}
		}
	}

	// 2) Dormant reactivation.
	if in.DormantCustomers >= 50 {
		// Conservative response-to-sale assumptions, stated explicitly.
		low, mid, high := 0.01, 0.025, 0.04
		cost := math.Min(1500, float64(in.DormantCustomers)*1.5)
		// Operational capacity cap: a campaign cannot credibly deliver more
		// sales in a month than ~150% of current monthly sales volume.
		capSales := math.Max(float64(in.SalesMonth)*1.5, 10)
		cap := func(rate float64) float64 {
			return math.Min(float64(in.DormantCustomers)*rate, capSales)
		}
		add(Decision{
			ID: "reactivate", Type: "إعادة تنشيط عملاء",
			Title: fmt.Sprintf("رجّع عملاءك القدام (%s عميل) قبل ما تشتري عميل جديد", num(float64(in.DormantCustomers))),
			Do:    fmt.Sprintf("ابعت رسالة واتساب شخصية لعملائك القدام بعرض رجوع واضح على %s، على دفعات ١٠٠ يوميًا باعتمادك، مع سبب حقيقي للرجوع دلوقتي.", in.MainOffer),
			Dont:  "ما تبعتش خصم كبير لكل الناس، وما تبعتش رسالة واحدة مكررة للكل في يوم واحد.",
			Why:   fmt.Sprintf("عندك %s عميل سابق يعرفك ويثق فيك. العميل الجديد بيكلفك إعلان، ودول تكلفتهم رسالة بس.", num(float64(in.DormantCustomers))),
			Evidence: []string{
				fmt.Sprintf("هامش العملية %s ج، فحتى لو رجع ١٪ بس = %.0f عملية = %s ج ربح", num(marginPerSale), float64(in.DormantCustomers)*low, num(float64(in.DormantCustomers)*low*marginPerSale)),
			},
			CostEGP: r0(cost),
			ExpectedProfit: rng(cap(low)*marginPerSale-cost,
				cap(mid)*marginPerSale-cost,
				cap(high)*marginPerSale-cost),
			ExpectedSales: rng(cap(low), cap(mid), cap(high)),
			Assumptions:   []string{"نسبة رجوع وشراء بين ١٪ و٤٪ من القاعدة (افتراض متحفظ لازم يتقاس على أول دفعة ١٠٠)، وبسقف طاقة تشغيلية ١٥٠٪ من مبيعاتك الشهرية الحالية عشان الرقم يبقى قابل للتنفيذ فعليًا", "الرسائل بموافقة العملاء وعلى دفعات عشان حماية الرقم"},
			Risk:          "إزعاج أو حظر لو الرسائل عشوائية — دفعات صغيرة وصياغة شخصية وزر إيقاف.",
			Confidence:    "متوسطة — أول دفعة هتحسم الرقم الحقيقي",
			Tasks: []Task{
				{"جهّز قائمة القدام وقسّمها دفعات ١٠٠", "فريقك", 1, "قائمة نظيفة بأرقام صحيحة"},
				{"ابعت أول دفعة وقيس الرد والحجز", "صاحب النشاط", 2, "نسبة رد وحجز أول دفعة"},
				{"كمّل أو عدّل العرض حسب نتيجة أول دفعة", "Growth OS", 4, "قرار استمرار بأرقام حقيقية"},
			},
		})
	}

	// 3) Funnel leak: messages not converting to bookings.
	if in.MessagesMonth >= 50 && msgToBooking < 25 {
		extraBookings := float64(in.MessagesMonth) * 0.05
		extraSales := extraBookings * bookingToSale / 100
		profit := extraSales * marginPerSale
		add(Decision{
			ID: "funnel-leak", Type: "رسالة بيع ورد",
			Title: fmt.Sprintf("سدّ تسريب الرسائل: %.0f٪ بس من رسائلك بتوصل لحجز", msgToBooking),
			Do:    "غيّر أول رد: سعر واضح + سؤال واحد يقفل الحجز + اختيارين للموعد، ورد في أقل من ٥ دقائق في ساعات الشغل. جرّب الصياغة الجديدة أسبوع وقارن.",
			Dont:  "ما تزودش إعلانات تجيب رسائل أكتر قبل ما تصلح تحويل الرسائل اللي عندك أصلًا.",
			Why:   fmt.Sprintf("بيجيلك %s رسالة شهريًا وبيتحول منها %s حجز بس. كل نقطة تحويل زيادة بتساوي فلوس من غير صرف إضافي.", num(float64(in.MessagesMonth)), num(float64(in.BookingsMonth))),
			Evidence: []string{
				fmt.Sprintf("رفع التحويل ٥ نقاط بس = %.0f حجز إضافي ≈ %.1f عملية بيع عند نسبة إغلاقك الحالية %.0f٪", extraBookings, extraSales, bookingToSale),
				fmt.Sprintf("متوسط زمن ردك الحالي %.0f دقيقة", in.ReplyMinutes),
			},
			CostEGP: 0, ExpectedProfit: rng(profit*0.4, profit*0.7, profit),
			ExpectedSales: rng(extraSales*0.4, extraSales*0.7, extraSales),
			Assumptions:   []string{"سيناريو تحسن ٥ نقاط في تحويل الرسالة لحجز — هدف اختبار مش وعد", "نسبة إغلاق الحجز لبيع تفضل زي ما هي"},
			Risk:          "لو سبب التسريب السعر نفسه مش الرد، التحسن هيبقى أقل — الاختبار أسبوع وبيتقاس.",
			Confidence:    "متوسطة",
			Tasks: []Task{
				{"اعتمد صياغة الرد الجديد ودرّب اللي بيرد", "صاحب النشاط", 1, "زمن الرد أقل من ٥ دقائق"},
				{"قارن تحويل الرسالة لحجز بعد أسبوع", "Growth OS", 7, "نسبة التحويل قبل/بعد"},
			},
		})
	}

	// 4) No-show reduction.
	if in.NoShowPct >= 10 && in.BookingsMonth >= 20 {
		recovered := float64(in.BookingsMonth) * in.NoShowPct / 100 * 0.4
		sales := recovered * bookingToSale / 100
		profit := sales * marginPerSale
		add(Decision{
			ID: "no-show", Type: "تأكيد حجوزات",
			Title:    fmt.Sprintf("قلّل عدم الحضور (%.0f٪) بتأكيد قبل الموعد بيوم", in.NoShowPct),
			Do:       "رسالة تأكيد واتساب قبل الموعد بـ٢٤ ساعة فيها زرار تأكيد/تأجيل، واللي ما يأكدش مكانه يروح لقائمة انتظار.",
			Dont:     "ما تعتمدش على ذاكرة العميل، وما تحجزش فوق طاقتك تعويضًا عن الغياب.",
			Why:      fmt.Sprintf("من %s حجز شهريًا بيضيع حوالي %.0f حجز عدم حضور — وقت ومكان مدفوع تمنهم ومش بيتباعوا.", num(float64(in.BookingsMonth)), float64(in.BookingsMonth)*in.NoShowPct/100),
			Evidence: []string{fmt.Sprintf("استرداد ٤٠٪ بس من الغياب = %.0f حجز راجع ≈ %.1f عملية بيع", recovered, sales)},
			CostEGP:  0, ExpectedProfit: rng(profit*0.5, profit*0.75, profit),
			ExpectedSales: rng(sales*0.5, sales*0.75, sales),
			Assumptions:   []string{"التأكيد المسبق يسترد ٤٠٪ من عدم الحضور كسيناريو اختبار", "نسبة إغلاق الحاضرين تفضل زي ما هي"},
			Risk:          "رسائل زيادة تزعج العميل — رسالة واحدة قصيرة بس.",
			Confidence:    "متوسطة",
			Tasks: []Task{
				{"فعّل رسالة التأكيد قبل الموعد بيوم", "فريقك", 1, "نسبة التأكيد"},
				{"قيس عدم الحضور بعد أسبوعين", "Growth OS", 14, "نسبة عدم حضور قبل/بعد"},
			},
		})
	}

	// 5) Pricing vs competitors.
	if len(in.Competitors) > 0 {
		var sumPrice, sumRating float64
		for _, c := range in.Competitors {
			sumPrice += c.Price
			sumRating += c.Rating
		}
		avgPrice := sumPrice / float64(len(in.Competitors))
		avgRating := sumRating / float64(len(in.Competitors))
		if in.PriceEGP < avgPrice*0.9 && in.Rating >= avgRating && in.SalesMonth > 0 {
			raise := avgPrice*0.97 - in.PriceEGP
			profit := raise * float64(in.SalesMonth)
			add(Decision{
				ID: "pricing-up", Type: "تسعير وعرض",
				Title:    "ارفع سعرك — إنت أرخص من منافسينك وتقييمك مش أقل منهم",
				Do:       fmt.Sprintf("ارفع سعر %s من %s إلى %s ج تدريجيًا للعملاء الجداد، مع إبراز تقييمك %.1f في الإعلان والرد.", in.MainOffer, num(in.PriceEGP), num(avgPrice*0.97), in.Rating),
				Dont:     "ما تعملش خصومات وانت أصلًا الأرخص — الخصم هنا بياكل هامشك من غير ما يزود ثقة.",
				Why:      fmt.Sprintf("متوسط سعر منافسينك %s ج ومتوسط تقييمهم %.1f، وانت سعرك %s وتقييمك %.1f. العميل مش هيشك فيك لو قربت من السوق.", num(avgPrice), avgRating, num(in.PriceEGP), in.Rating),
				Evidence: []string{fmt.Sprintf("الرفع %s ج × %s عملية شهريًا = %s ج ربح إضافي لو المبيعات ثبتت", num(raise), num(float64(in.SalesMonth)), num(profit))},
				CostEGP:  0, ExpectedProfit: rng(profit*0.5, profit*0.8, profit),
				ExpectedSales: Range{0, 0, 0},
				Assumptions:   []string{"حجم المبيعات يفضل قريب بعد الرفع التدريجي — المدى بيحسب احتمال نزول المبيعات", "أسعار المنافسين اللي دخلتها محدثة"},
				Risk:          "حساسية سعر عند شريحة من عملائك — ارفع للجداد الأول وقيس أسبوعين.",
				Confidence:    "متوسطة",
				Tasks: []Task{
					{"حدّث السعر في الإعلان والردود للعملاء الجداد", "صاحب النشاط", 1, "سعر جديد معلن بوضوح"},
					{"قارن تحويل الرسالة لبيع بعد أسبوعين", "Growth OS", 14, "التحويل ما ينزلش أكتر من ١٥٪"},
				},
			})
		} else if in.PriceEGP > avgPrice*1.15 && in.Rating <= avgRating {
			add(Decision{
				ID: "pricing-value", Type: "تسعير وعرض",
				Title:    "سعرك أعلى من السوق وتقييمك مش أعلى — برّر الفرق أو قرّب السعر",
				Do:       "يا تضيف قيمة واضحة في العرض (ضمان/متابعة/هدية مرتبطة) تبرر الفرق، يا تعمل باقة بداية بسعر قريب من السوق. اختبر أسبوعين.",
				Dont:     "ما تنزلش سعرك الأساسي فجأة وما تعملش خصم دائم يبوظ صورتك.",
				Why:      fmt.Sprintf("سعرك %s ج مقابل متوسط منافسين %s ج، وتقييمك %.1f مقابل %.1f عندهم. العميل شايف فرق سعر من غير فرق ثقة.", num(in.PriceEGP), num(avgPrice), in.Rating, avgRating),
				Evidence: []string{fmt.Sprintf("فرق السعر %.0f٪ فوق متوسط السوق", pct(in.PriceEGP-avgPrice, avgPrice))},
				CostEGP:  0, ExpectedProfit: rng(0, marginPerSale*float64(in.SalesMonth)*0.1, marginPerSale*float64(in.SalesMonth)*0.2),
				ExpectedSales: rng(0, float64(in.SalesMonth)*0.1, float64(in.SalesMonth)*0.2),
				Assumptions:   []string{"سيناريو تحسن مبيعات ١٠–٢٠٪ لو اتبرر السعر أو اتقرب — لازم اختبار", "بيانات المنافسين المدخلة صحيحة"},
				Risk:          "تغيير العرض ممكن يربك العملاء الحاليين — طبّقه على الجداد الأول.",
				Confidence:    "منخفضة لمتوسطة — قرار اختبار",
				Tasks: []Task{
					{"صيغ عرض القيمة أو باقة البداية", "صاحب النشاط", 2, "عرض مكتوب واضح"},
					{"اختبر أسبوعين وقارن التحويل", "Growth OS", 14, "تحويل الرسالة لبيع قبل/بعد"},
				},
			})
		}
	}

	// 6) Top complaint fix.
	if len(in.Complaints) > 0 {
		top := in.Complaints[0]
		var total int64
		for _, c := range in.Complaints {
			total += c.Count
			if c.Count > top.Count {
				top = c
			}
		}
		if total > 0 && top.Count >= 3 {
			share := pct(float64(top.Count), float64(total))
			recoveredSales := float64(top.Count) * 0.3
			profit := recoveredSales * marginPerSale
			add(Decision{
				ID: "complaint-fix", Type: "شكوى متكررة",
				Title:    fmt.Sprintf("صلّح شكوى «%s» — %.0f٪ من شكاواك", top.Topic, share),
				Do:       fmt.Sprintf("حط حل مكتوب لشكوى %s: رد جاهز بالعامية + تعديل في خطوة الشغل اللي بتسببها + متابعة بعد الحل وطلب تقييم.", top.Topic),
				Dont:     "ما تردش ردود عامة من نوع «آسفين» من غير حل فعلي، وما تخبيش الشكوى.",
				Why:      fmt.Sprintf("الشكوى اتكررت %d مرة من أصل %d شكوى. كل شكوى مش متصلحة بتخوف عميل جديد بيقرأ التقييمات.", top.Count, total),
				Evidence: []string{fmt.Sprintf("تقييمك الحالي %.1f من %s تقييم — إصلاح السبب الأول أسرع طريق لرفعه", in.Rating, num(float64(in.ReviewsCount)))},
				CostEGP:  0, ExpectedProfit: rng(profit*0.4, profit*0.7, profit),
				ExpectedSales: rng(recoveredSales*0.4, recoveredSales*0.7, recoveredSales),
				Assumptions:   []string{"استرداد ٣٠٪ من العملاء المتضررين كسيناريو — الأثر الأكبر على التقييم والثقة وبيتقاس", "الشكاوى المدخلة من فترة حديثة"},
				Risk:          "لو السبب تشغيلي عميق، الرد وحده مش كفاية — لازم تعديل الخطوة نفسها.",
				Confidence:    "متوسطة",
				Tasks: []Task{
					{"اكتب رد الحل واعتمده", "صاحب النشاط", 1, "رد معتمد جاهز"},
					{"عدّل خطوة الشغل المسببة للشكوى", "فريقك", 3, "الشكوى تقل في أسبوعين"},
					{"تابع المتضررين واطلب تقييم بعد الحل", "فريقك", 7, "تقييمات جديدة بعد الحل"},
				},
			})
		}
	}

	sort.Slice(decisions, func(i, j int) bool { return decisions[i].ImpactScore > decisions[j].ImpactScore })

	// Visuals data: funnel, channels, competitors scatter, money curve.
	funnel := []map[string]any{
		{"stage": "رسائل", "value": in.MessagesMonth},
		{"stage": "حجوزات", "value": in.BookingsMonth},
		{"stage": "مبيعات", "value": in.SalesMonth},
	}
	channelBars := []map[string]any{}
	for _, c := range chs {
		channelBars = append(channelBars, map[string]any{
			"name": c.Name, "spend_egp": r0(c.SpendEGP), "cpl_egp": r0(c.CPL),
			"profit_egp": r0(c.Profit), "messages": c.Messages, "sales": c.Sales,
			"losing": c.Profit < 0,
		})
	}
	competitorPoints := []map[string]any{
		{"name": in.BrandName, "price_egp": in.PriceEGP, "rating": in.Rating, "you": true},
	}
	for _, c := range in.Competitors {
		competitorPoints = append(competitorPoints, map[string]any{
			"name": c.Name, "price_egp": c.Price, "rating": c.Rating, "you": false, "area": c.Area,
		})
	}
	// Money curve: cumulative monthly profit now vs if top decision lands mid-case.
	currentMonthlyProfit := float64(in.SalesMonth)*marginPerSale - totalSpend
	topMid := 0.0
	if len(decisions) > 0 {
		topMid = decisions[0].ExpectedProfit.Mid
	}
	curve := []map[string]any{}
	cumNow, cumTop := 0.0, 0.0
	for m := 1; m <= 6; m++ {
		cumNow += currentMonthlyProfit
		cumTop += currentMonthlyProfit + topMid
		curve = append(curve, map[string]any{"month": m, "now_egp": r0(cumNow), "with_decision_egp": r0(cumTop)})
	}

	rep := DecisionReport{
		Brand:     in.BrandName,
		Decisions: decisions,
		Metrics: map[string]any{
			"margin_per_sale_egp": r0(marginPerSale), "avg_ticket_egp": r0(avgTicket),
			"msg_to_booking_pct": msgToBooking, "booking_to_sale_pct": bookingToSale,
			"msg_to_sale_pct": msgToSale, "max_cpl_egp": r0(maxCPL),
			"total_spend_egp": r0(totalSpend), "current_monthly_profit_egp": r0(currentMonthlyProfit),
			"rating": in.Rating,
		},
		Visuals: map[string]any{
			"funnel": funnel, "channels": channelBars,
			"competitors": competitorPoints, "money_curve": curve,
		},
		Disclaimer: "كل رقم متوقع مدى بافتراضات مكتوبة جنبه، مبني على بياناتك اللي دخلتها — مش وعد بنتيجة. القرار النهائي والتنفيذ باعتمادك.",
	}
	if len(decisions) > 0 {
		top := decisions[0]
		rep.Top = &top
		rep.Headline = top.Title
	} else {
		rep.Headline = "بياناتك مش كفاية لقرار واثق — كمّل أرقام القنوات والشكاوى والمنافسين"
	}
	return rep
}

func num(v float64) string {
	s := fmt.Sprintf("%.0f", v)
	// thousands separator
	neg := strings.HasPrefix(s, "-")
	if neg {
		s = s[1:]
	}
	var out []byte
	for i, c := range []byte(s) {
		if i > 0 && (len(s)-i)%3 == 0 {
			out = append(out, ',')
		}
		out = append(out, c)
	}
	if neg {
		return "-" + string(out)
	}
	return string(out)
}

type SavedDecision struct {
	ID        int64           `json:"id"`
	TenantID  int64           `json:"tenant_id"`
	Brand     string          `json:"brand"`
	Report    json.RawMessage `json:"report"`
	Status    string          `json:"status"`
	CreatedAt int64           `json:"created_at"`
}

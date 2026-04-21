import { Badge } from '@/components/ui/badge'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { TrendingUp, TrendingDown, Users, DollarSign, BarChart3, Activity } from 'lucide-react'

export default function Overview() {
  const stats = [
    {
      title: 'Total Revenue',
      value: '$45,231.89',
      trend: '+20.1%',
      trendDirection: 'up',
      description: 'from last month',
      icon: DollarSign,
    },
    {
      title: 'Subscriptions',
      value: '2,350',
      trend: '+180.1%',
      trendDirection: 'up',
      description: 'from last month',
      icon: Users,
    },
    {
      title: 'Sales',
      value: '12,234',
      trend: '+19%',
      trendDirection: 'up',
      description: 'from last month',
      icon: BarChart3,
    },
    {
      title: 'Active Users',
      value: '573',
      trend: '+201',
      trendDirection: 'up',
      description: 'since last hour',
      icon: Activity,
    },
  ]

  return (
    <div className="space-y-8">
      <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-4">
        {stats.map((stat, i) => {
          const Icon = stat.icon
          return (
            <Card key={i} className="border-border">
              <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-3">
                <CardTitle className="text-sm font-medium text-muted-foreground">
                  {stat.title}
                </CardTitle>
                <div className="rounded-lg bg-secondary p-2">
                  <Icon className="h-4 w-4 text-muted-foreground" />
                </div>
              </CardHeader>
              <CardContent>
                <div className="text-3xl font-bold text-foreground">{stat.value}</div>
                <div className="mt-3 flex items-center gap-2">
                  <Badge
                    variant="outline"
                    className={`text-xs flex items-center gap-1 ${
                      stat.trendDirection === 'up'
                        ? 'border-green-200 bg-green-50 text-green-700 dark:border-green-800 dark:bg-green-900/20 dark:text-green-400'
                        : 'border-red-200 bg-red-50 text-red-700 dark:border-red-800 dark:bg-red-900/20 dark:text-red-400'
                    }`}
                  >
                    {stat.trendDirection === 'up' ? (
                      <TrendingUp className="h-3 w-3" />
                    ) : (
                      <TrendingDown className="h-3 w-3" />
                    )}
                    {stat.trend}
                  </Badge>
                  <span className="text-xs text-muted-foreground">{stat.description}</span>
                </div>
              </CardContent>
            </Card>
          )
        })}
      </div>
    </div>
  )
}

import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { BarChart3, LineChart as LineChartIcon, TrendingUp } from 'lucide-react'

export default function Analytics() {
  return (
    <div className="space-y-4">
      <div className="grid gap-4 md:grid-cols-2">
        <Card className="border-border">
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <BarChart3 className="h-5 w-5" />
              Sales Trend
            </CardTitle>
            <CardDescription>Monthly sales performance</CardDescription>
          </CardHeader>
          <CardContent>
            <div className="h-64 flex items-center justify-center bg-secondary rounded-lg">
              <p className="text-muted-foreground">Chart simulation</p>
            </div>
          </CardContent>
        </Card>

        <Card className="border-border">
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <LineChartIcon className="h-5 w-5" />
              Growth Rate
            </CardTitle>
            <CardDescription>Year-over-year growth</CardDescription>
          </CardHeader>
          <CardContent>
            <div className="h-64 flex items-center justify-center bg-secondary rounded-lg">
              <p className="text-muted-foreground">Chart simulation</p>
            </div>
          </CardContent>
        </Card>
      </div>

      <Card className="border-border">
        <CardHeader>
          <CardTitle className="flex items-center gap-2">
            <TrendingUp className="h-5 w-5" />
            Analytics Summary
          </CardTitle>
          <CardDescription>Key metrics and insights</CardDescription>
        </CardHeader>
        <CardContent>
          <div className="space-y-4">
            <div className="flex items-center justify-between p-3 rounded-lg bg-secondary">
              <span className="font-medium">Conversion Rate</span>
              <span className="text-foreground font-bold">3.24%</span>
            </div>
            <div className="flex items-center justify-between p-3 rounded-lg bg-secondary">
              <span className="font-medium">Average Order Value</span>
              <span className="text-foreground font-bold">$324.50</span>
            </div>
            <div className="flex items-center justify-between p-3 rounded-lg bg-secondary">
              <span className="font-medium">Customer Retention</span>
              <span className="text-foreground font-bold">87%</span>
            </div>
          </div>
        </CardContent>
      </Card>
    </div>
  )
}

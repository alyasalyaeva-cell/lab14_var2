import polars as pl
from import_data import load_weather_data
from clean_data import clean_data

def aggregate_analysis(df):
    print("=== Aggregation by city ===")
    city_stats = df.group_by("city").agg([
        pl.col("temp").mean().alias("avg_temp"),
        pl.col("temp").min().alias("min_temp"),
        pl.col("temp").max().alias("max_temp"),
        pl.col("humidity").mean().alias("avg_humidity"),
        pl.col("pressure").mean().alias("avg_pressure"),
        pl.col("wind_speed").mean().alias("avg_wind_speed"),
        pl.count().alias("measurements"),
    ]).sort("avg_temp", descending=True)

    print(city_stats)
    return city_stats

def weather_condition_summary(df):
    print("\n=== Summary by weather condition ===")
    cond_stats = df.group_by("description").agg([
        pl.col("temp").mean().alias("avg_temp"),
        pl.count().alias("count"),
    ]).sort("count", descending=True)

    print(cond_stats)
    return cond_stats

if __name__ == "__main__":
    raw = load_weather_data()
    if raw is not None:
        cleaned = clean_data(raw)
        aggregate_analysis(cleaned)
        weather_condition_summary(cleaned)

import duckdb
import time

def duckdb_analysis():
    conn = duckdb.connect()

    t0 = time.time()

    result = conn.execute("""
        SELECT
            city,
            AVG(temp) as avg_temp,
            MIN(temp) as min_temp,
            MAX(temp) as max_temp,
            AVG(humidity) as avg_humidity,
            AVG(pressure) as avg_pressure,
            AVG(wind_speed) as avg_wind_speed,
            COUNT(*) as measurements
        FROM 'data/weather_clean.parquet'
        WHERE temp > -20 AND temp < 45
        GROUP BY city
        HAVING COUNT(*) > 0
        ORDER BY avg_temp DESC
    """).fetchdf()

    t1 = time.time()

    print("=== DuckDB SQL Analysis ===")
    print(result)
    print(f"\nDuckDB query time: {t1 - t0:.4f} seconds")

    conn.close()
    return result

def compare_with_polars():
    import polars as pl

    t0 = time.time()
    df = pl.read_parquet("data/weather_clean.parquet")
    city_stats = df.group_by("city").agg([
        pl.col("temp").mean().alias("avg_temp"),
        pl.col("temp").min().alias("min_temp"),
        pl.col("temp").max().alias("max_temp"),
        pl.col("humidity").mean().alias("avg_humidity"),
        pl.col("pressure").mean().alias("avg_pressure"),
        pl.col("wind_speed").mean().alias("avg_wind_speed"),
        pl.count().alias("measurements"),
    ]).sort("avg_temp", descending=True)
    t1 = time.time()

    print(f"\nPolars query time: {t1 - t0:.4f} seconds")
    return city_stats

if __name__ == "__main__":
    duckdb_analysis()
    compare_with_polars()

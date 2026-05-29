import polars as pl
import glob
import os

def load_weather_data(data_dir="../data"):
    json_files = glob.glob(os.path.join(data_dir, "weather_*.json"))
    if not json_files:
        print("No JSON files found in", data_dir)
        return None

    dfs = []
    for f in sorted(json_files):
        df = pl.read_json(f, schema={
            "city": pl.Utf8,
            "temp": pl.Float64,
            "feels_like": pl.Float64,
            "humidity": pl.Int64,
            "pressure": pl.Int64,
            "wind_speed": pl.Float64,
            "description": pl.Utf8,
            "timestamp": pl.Utf8,
        })
        dfs.append(df)

    df = pl.concat(dfs)
    df = df.with_columns(pl.col("timestamp").str.strptime(pl.Datetime, "%+"))
    return df

if __name__ == "__main__":
    df = load_weather_data()
    if df is not None:
        print("=== First 5 rows ===")
        print(df.head())
        print("\n=== Basic info ===")
        print(f"Rows: {df.height}, Columns: {df.width}")
        print("\n=== Schema ===")
        print(df.schema)
        print("\n=== Null counts ===")
        print(df.null_count())
        print("\n=== Summary statistics ===")
        print(df.describe())

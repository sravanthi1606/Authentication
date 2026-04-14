import React, { useState } from "react";
import {
  Box,
  Card,
  CardContent,
  TextField,
  Button,
  Typography,
  Checkbox,
  FormControlLabel,
  Link,
} from "@mui/material";
import { useFormik } from "formik";
import * as Yup from "yup";
import { useNavigate } from "react-router-dom";

function Login() {
  const navigate = useNavigate();
  const [showPassword, setShowPassword] = useState(false);

  // ✅ Formik setup
  const formik = useFormik({
    initialValues: {
      email: "",
      password: "",
    },

    validationSchema: Yup.object({
      email: Yup.string()
        .email("Invalid email format")
        .required("Email is required"),
      password: Yup.string().required("Password is required"),
    }),

    onSubmit: (values) => {
      console.log("Login Data:", values);
    },
  });

  return (
    <Box
      sx={{
        height: "100vh",
        backgroundColor: "#117a8b",
        display: "flex",
        justifyContent: "center",
        alignItems: "center",
      }}
    >
      <Card sx={{ width: 400, borderRadius: 2, boxShadow: 3 }}>
        <CardContent sx={{ p: 4 }}>
          <Typography variant="h5" align="center" gutterBottom>
            Login
          </Typography>

          <Box component="form" onSubmit={formik.handleSubmit}>
            {/* Email */}
            <Typography variant="body2" sx={{ mb: 1 }}>
              Email:
            </Typography>

            <TextField
              fullWidth
              name="email"
              placeholder="Enter email"
              size="small"
              value={formik.values.email}
              onChange={formik.handleChange}
              onBlur={formik.handleBlur}
              sx={{ mb: 2 }}
              error={formik.touched.email && Boolean(formik.errors.email)}
              helperText={formik.touched.email && formik.errors.email}
            />

            {/* Password */}
            <Typography variant="body2" sx={{ mb: 1 }}>
              Password:
            </Typography>

            <TextField
              fullWidth
              name="password"
              type={showPassword ? "text" : "password"}
              placeholder="Enter password"
              size="small"
              value={formik.values.password}
              onChange={formik.handleChange}
              onBlur={formik.handleBlur}
              sx={{ mb: 1 }}
              error={formik.touched.password && Boolean(formik.errors.password)}
              helperText={formik.touched.password && formik.errors.password}
            />

            {/* Show Password */}
            <FormControlLabel
              control={
                <Checkbox
                  size="small"
                  checked={showPassword}
                  onChange={(e) => setShowPassword(e.target.checked)}
                />
              }
              label="Show Password"
              sx={{ mb: 2 }}
            />

            {/* Submit */}
            <Button
              fullWidth
              type="submit"
              variant="contained"
              sx={{
                backgroundColor: "#117a8b",
                py: 1.2,
                "&:hover": {
                  backgroundColor: "#0f6674",
                },
              }}
            >
              SIGN IN
            </Button>
          </Box>

          {/* Links */}
          <Box sx={{ textAlign: "center", mt: 3 }}>
            <Typography variant="body2">
              Forgot{" "}
              <Link href="#" underline="hover">
                Username / Password?
              </Link>
            </Typography>

            <Typography variant="body2" sx={{ mt: 1 }}>
              Don't have an account?{" "}
              <Link
                component="button"
                onClick={() => navigate("/signup")}
                underline="hover"
              >
                Sign up
              </Link>
            </Typography>
          </Box>
        </CardContent>
      </Card>
    </Box>
  );
}

export default Login;
